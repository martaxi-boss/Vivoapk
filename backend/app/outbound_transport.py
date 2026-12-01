import ipaddress
import ssl
import time
from collections.abc import Iterable

import httpcore
import httpx

from app.url_safety import ResolvedOutboundTarget


class PinnedIPNetworkBackend(httpcore.NetworkBackend):
    def __init__(
        self,
        *,
        hostname: str,
        port: int,
        addresses: tuple[str, ...],
        backend: httpcore.NetworkBackend | None = None,
    ) -> None:
        if not addresses:
            raise ValueError("at least one validated address is required")
        normalized: list[str] = []
        for address in addresses:
            parsed = ipaddress.ip_address(address)
            if not parsed.is_global:
                raise ValueError("pinned address must be public")
            normalized.append(parsed.compressed)
        self._hostname = hostname.rstrip(".").casefold()
        self._port = port
        self._addresses = tuple(dict.fromkeys(normalized))
        self._backend = backend or httpcore.SyncBackend()

    def connect_tcp(
        self,
        host: str,
        port: int,
        timeout: float | None = None,
        local_address: str | None = None,
        socket_options: Iterable[tuple] | None = None,
    ) -> httpcore.NetworkStream:
        if host.rstrip(".").casefold() != self._hostname or port != self._port:
            raise httpcore.ConnectError("unexpected outbound destination")

        last_error: BaseException | None = None
        for address in self._addresses:
            try:
                stream = self._backend.connect_tcp(
                    host=address,
                    port=port,
                    timeout=timeout,
                    local_address=local_address,
                    socket_options=socket_options,
                )
            except (httpcore.ConnectError, httpcore.ConnectTimeout) as exc:
                last_error = exc
                continue

            peer = stream.get_extra_info("server_addr")
            if peer is None:
                stream.close()
                raise httpcore.ConnectError("connected peer address is unavailable")
            peer_address = str(peer[0]) if isinstance(peer, tuple) else str(peer)
            peer_port = peer[1] if isinstance(peer, tuple) and len(peer) > 1 else port
            try:
                parsed_peer = ipaddress.ip_address(peer_address)
            except ValueError:
                stream.close()
                raise httpcore.ConnectError("connected peer address is invalid") from None
            if not parsed_peer.is_global or parsed_peer.compressed != address or peer_port != port:
                stream.close()
                raise httpcore.ConnectError(
                    "connected peer did not match pinned public destination"
                )
            return stream

        if last_error is not None:
            raise last_error
        raise httpcore.ConnectError("unable to connect to pinned destination")

    def connect_unix_socket(
        self,
        path: str,
        timeout: float | None = None,
        socket_options: Iterable[tuple] | None = None,
    ) -> httpcore.NetworkStream:
        raise httpcore.ConnectError("unix sockets are not allowed")

    def sleep(self, seconds: float) -> None:
        self._backend.sleep(seconds)


class _PinnedResponseStream(httpx.SyncByteStream):
    """Own the pinned httpcore response until consumption or cancellation."""

    def __init__(self, response, request, limit: int, deadline: float):
        self._response = response
        self._request = request
        self._limit = limit
        self._deadline = deadline
        self._closed = False

    def __iter__(self):
        received = 0
        try:
            for chunk in self._response.iter_stream():
                received += len(chunk)
                if received > self._limit or time.monotonic() > self._deadline:
                    raise httpx.RequestError(
                        "provider catalogue transfer budget exceeded", request=self._request
                    )
                yield chunk
            if time.monotonic() > self._deadline:
                raise httpx.RequestError(
                    "provider catalogue transfer budget exceeded", request=self._request
                )
        except httpcore.TimeoutException:
            raise httpx.TimeoutException(
                "upstream request timed out", request=self._request
            ) from None
        except (httpcore.NetworkError, httpcore.ProtocolError):
            raise httpx.RequestError(
                "upstream connection failed", request=self._request
            ) from None
        finally:
            self.close()

    def close(self):
        if not self._closed:
            self._closed = True
            self._response.close()


class PinnedHTTPTransport(httpx.BaseTransport):
    def __init__(
        self,
        target: ResolvedOutboundTarget,
        *,
        network_backend: httpcore.NetworkBackend | None = None,
        max_response_bytes: int | None = None,
        stream_catalogue: bool = False,
    ) -> None:
        ceiling = (1024 if stream_catalogue else 16) * 1024 * 1024
        if max_response_bytes is not None and not 1 <= max_response_bytes <= ceiling:
            raise ValueError("invalid upstream response cap")
        if stream_catalogue and max_response_bytes is None:
            raise ValueError("streaming catalogue requires a transfer budget")
        self._max_response_bytes = max_response_bytes
        self._stream_catalogue = stream_catalogue
        ssl_context = httpx.create_ssl_context(verify=True, trust_env=False)
        if ssl_context.verify_mode == ssl.CERT_NONE or not ssl_context.check_hostname:
            raise RuntimeError("TLS verification must remain enabled")
        backend = PinnedIPNetworkBackend(
            hostname=target.hostname,
            port=target.port,
            addresses=target.addresses,
            backend=network_backend,
        )
        self._pool = httpcore.ConnectionPool(
            ssl_context=ssl_context,
            http1=True,
            http2=False,
            retries=0,
            network_backend=backend,
        )

    def handle_request(self, request: httpx.Request) -> httpx.Response:
        core_request = httpcore.Request(
            method=request.method,
            url=httpcore.URL(
                scheme=request.url.raw_scheme,
                host=request.url.raw_host,
                port=request.url.port,
                target=request.url.raw_path,
            ),
            headers=request.headers.raw,
            content=request.stream,
            extensions=request.extensions,
        )
        try:
            deadline = time.monotonic() + 240
            core_response = self._pool.handle_request(core_request)
            if self._stream_catalogue:
                return httpx.Response(
                    status_code=core_response.status,
                    headers=core_response.headers,
                    stream=_PinnedResponseStream(
                        core_response, request, self._max_response_bytes, deadline
                    ),
                    extensions=core_response.extensions,
                    request=request,
                )
            try:
                # The catalogue endpoint can return very large provider payloads.
                # Bound streaming reads BEFORE buffering them into Python memory.
                chunks = bytearray()
                for chunk in core_response.iter_stream():
                    if (self._max_response_bytes is not None
                            and len(chunks) + len(chunk) > self._max_response_bytes):
                        raise httpx.RequestError("provider response exceeds the configured limit", request=request)
                    chunks.extend(chunk)
                content = bytes(chunks)
            finally:
                core_response.close()
        except httpcore.TimeoutException as exc:
            raise httpx.TimeoutException(
                "upstream request timed out",
                request=request,
            ) from exc
        except (httpcore.NetworkError, httpcore.ProtocolError) as exc:
            raise httpx.RequestError(
                "upstream connection failed",
                request=request,
            ) from exc

        return httpx.Response(
            status_code=core_response.status,
            headers=core_response.headers,
            content=content,
            extensions=core_response.extensions,
            request=request,
        )

    def close(self) -> None:
        self._pool.close()
