"""Consecutive private file windows on one bounded, validated HTTP response.

The existing file player and registry still perform BOTH fresh entitlement checks
for every <=4MiB API read. Only consecutive bytes of the SAME live HTTP response
are retained; seeking discards that response and its small framing buffer.
"""

import re
import time
from contextlib import ExitStack, contextmanager
from functools import partial

import httpcore

from app.schemas import CatalogKind
from app.services.media_body import (
    _ALLOWED_TYPES,
    _CONTENT_RANGE,
    MediaBody,
    MediaReadError,
    _require_media_transport,
    open_media_body,
)
from app.services.private_file import MAX_FILE_BYTES, MAX_WINDOW_BYTES
from app.url_safety import DNSResolutionFailure, UnsafeOutboundURL


class FiniteResponseCursor:
    RESPONSE_BYTES = 32 * 1024 * 1024

    def __init__(
        self,
        source,
        *,
        body_reader=None,
        allow_authorized_http=False,
        allow_provider_redirects=False,
        clock=time.monotonic,
    ):
        if source.asset.kind not in (CatalogKind.VOD, CatalogKind.SERIES):
            raise MediaReadError("Finite media required")
        _require_media_transport(source, allow_authorized_http=allow_authorized_http)
        self._source = source
        self._reader = body_reader or partial(
            open_media_body,
            allow_authorized_http=allow_authorized_http,
            allow_provider_redirects=allow_provider_redirects,
        )
        self._clock = clock
        self._stack = self._iterator = None
        self._pending = bytearray()
        self._next = self._identity = self._response_end = None
        self._opened = 0.0
        self._closed = False
        self._stats = {"responses_opened": 0, "windows_read": 0, "bytes_consumed": 0, "disconnects": 0}

    def statistics(self):
        return dict(
            self._stats,
            connected=self._stack is not None,
            pending_bytes=len(self._pending),
            closed=self._closed,
        )

    def _disconnect(self):
        stack, self._stack = self._stack, None
        self._iterator = self._next = self._response_end = None
        self._pending.clear()
        if stack is not None:
            self._stats["disconnects"] += 1
            stack.close()

    def close(self):
        self._closed = True
        self._source = None
        self._disconnect()

    def _connect(self, start, validator):
        self._disconnect()
        total_bound = self._identity[0] if self._identity else MAX_FILE_BYTES
        end = min(start + self.RESPONSE_BYTES, total_bound) - 1
        self._opened = self._clock()
        self._stack = ExitStack()
        # Reuse the SAME audited TLS/public-IP pinning/redirect/framing reader.
        # Its 32MiB response is consumed incrementally, never buffered as a whole.
        body = self._stack.enter_context(
            self._reader(
                self._source,
                range_header=f"bytes={start}-{end}",
                if_match=validator,
                max_bytes=self.RESPONSE_BYTES,
                max_seconds=30,
            )
        )
        self._stats["responses_opened"] += 1
        match = _CONTENT_RANGE.fullmatch(body.content_range or "")
        if match is None or body.content_type not in _ALLOWED_TYPES:
            raise MediaReadError("Invalid finite streaming response")
        first, last, total = map(int, match.groups())
        identity = (total, body.content_type, body.etag)
        if (
            first != start
            or not 0 <= start <= last < total <= MAX_FILE_BYTES
            or last != min(start + self.RESPONSE_BYTES, total) - 1
            or body.content_length != last - start + 1
            or (validator is not None and validator != body.etag)
            or (self._identity is not None and self._identity != identity)
        ):
            raise MediaReadError("Finite representation changed")
        self._identity = identity
        self._response_end = last
        self._iterator = iter(body.chunks)
        self._next = start

    @contextmanager
    def __call__(self, source, *, range_header, if_match=None, max_bytes, max_seconds):
        try:
            match = re.fullmatch(r"bytes=([0-9]{1,18})-([0-9]{1,18})", range_header)
            if (
                self._closed
                or source is not self._source
                or match is None
                or type(max_bytes) is not int
                or not 1 <= max_bytes <= MAX_WINDOW_BYTES
                or not 0 < max_seconds <= 30
            ):
                raise MediaReadError("Invalid finite cursor request")
            start, end = map(int, match.groups())
            expected = end - start + 1
            if not 1 <= expected <= max_bytes:
                raise MediaReadError("Invalid finite cursor window")
            began = self._clock()
            if (
                self._stack is None
                or self._next != start
                or began - self._opened >= 20
                or end > self._response_end
            ):
                self._connect(start, if_match)
            total, mime, validator = self._identity
            if end >= total or (if_match is not None and if_match != validator):
                raise MediaReadError("Invalid finite cursor range")
            delivered = 0

            def chunks():
                nonlocal delivered
                while delivered < expected:
                    if self._clock() - began > max_seconds or self._clock() - self._opened > 30:
                        raise MediaReadError("Finite cursor deadline exceeded")
                    if not self._pending:
                        try:
                            block = next(self._iterator)
                        except StopIteration:
                            raise MediaReadError("Incomplete finite response") from None
                        if not isinstance(block, bytes) or len(block) > 65536:
                            raise MediaReadError("Invalid finite streaming chunk")
                        if not block:
                            continue
                        self._pending.extend(block)
                    take = min(expected - delivered, len(self._pending), 65536)
                    data = bytes(self._pending[:take])
                    del self._pending[:take]
                    delivered += take
                    self._next += take
                    self._stats["bytes_consumed"] += take
                    yield data

            yield MediaBody(mime, expected, f"bytes {start}-{end}/{total}", chunks(), validator)
            if delivered != expected:
                raise MediaReadError("Finite cursor window not consumed")
            self._stats["windows_read"] += 1
            if self._next == total:
                self._disconnect()
        except MediaReadError:
            self.close()
            raise
        except (
            httpcore.NetworkError,
            httpcore.TimeoutException,
            httpcore.ProtocolError,
            OSError,
            ValueError,
            DNSResolutionFailure,
            UnsafeOutboundURL,
        ):
            self.close()
            raise MediaReadError("Finite cursor read unavailable") from None
