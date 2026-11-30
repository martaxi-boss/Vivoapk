"""Private, authenticated image locators from an authorized catalogue snapshot."""
from __future__ import annotations

import base64
import binascii
import hmac
import json
import re
import time
from urllib.parse import urlsplit

from cryptography.exceptions import InvalidTag
from cryptography.hazmat.primitives.ciphers.aead import AESSIV

# One-hour issuance buckets; references expire within 24 hours.
# Deterministic within a bucket, without a new URL index or image cache.
_PATTERN = re.compile(r"^v1\.([0-9]{1,12})\.([A-Za-z0-9_-]+)$")
MAX_ARTWORK_REF = 5600


def safe_artwork_url(value: object) -> str | None:
    if (not isinstance(value, str) or not value or len(value) > 4096
            or any(ord(char) <= 32 or ord(char) == 127 for char in value)):
        return None
    try:
        if len(value.encode("utf-8")) > 4096:
            return None
        parsed = urlsplit(value)
        if (parsed.scheme not in ("http", "https") or not parsed.hostname
                or parsed.username is not None or parsed.password is not None
                or parsed.fragment or parsed.port == 0):
            return None
    except (ValueError, UnicodeError):
        return None
    return value


class ArtworkReference:
    def __init__(self, signing_key: str, *, clock=time.time):
        key = hmac.digest(
            signing_key.encode("utf-8"), b"vivoapk.artwork-reference.v1", "sha512"
        )
        self._cipher = AESSIV(key)
        self._clock = clock

    def _bucket(self) -> int:
        return int(self._clock()) // 3600

    @staticmethod
    def _aad(bucket: int, scope: tuple) -> list[bytes]:
        return [
            b"vivoapk.artwork-reference.v1",
            json.dumps([bucket, *scope], separators=(",", ":"), ensure_ascii=True).encode(),
        ]

    def seal(self, value: object, scope: tuple) -> str | None:
        url = safe_artwork_url(value)
        if url is None:
            return None
        bucket = self._bucket()
        encrypted = self._cipher.encrypt(url.encode("utf-8"), self._aad(bucket, scope))
        return f"v1.{bucket}." + base64.urlsafe_b64encode(encrypted).decode("ascii").rstrip("=")

    def open(self, reference: str, scope: tuple) -> str | None:
        if not isinstance(reference, str) or len(reference) > MAX_ARTWORK_REF:
            return None
        match = _PATTERN.fullmatch(reference)
        if not match:
            return None
        bucket = int(match[1])
        if not 0 <= self._bucket() - bucket < 24:
            return None
        encoded = match[2]
        try:
            encrypted = base64.b64decode(
                encoded + "=" * (-len(encoded) % 4), altchars=b"-_", validate=True
            )
            if base64.urlsafe_b64encode(encrypted).decode("ascii").rstrip("=") != encoded:
                return None
            raw = self._cipher.decrypt(encrypted, self._aad(bucket, scope))
            return safe_artwork_url(raw.decode("utf-8"))
        except (InvalidTag, ValueError, UnicodeError, binascii.Error):
            return None
