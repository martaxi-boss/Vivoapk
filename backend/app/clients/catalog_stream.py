"""Incrementally decode a provider JSON array; retain at most one bounded record.

A closing array and a clean EOF are required. No partial transfer is authoritative.
The overall byte/time budgets protect the worker, not a resident catalogue buffer.
"""
from __future__ import annotations

import codecs
import json
import re
import time
from collections.abc import Iterable, Iterator
from typing import Any

MAX_TRANSFER_BYTES = 1024 * 1024 * 1024
MAX_RECORD_CHARS = 512 * 1024
TRANSFER_SECONDS = 240
_SPACE = re.compile(r"[ \t\r\n]*")


def iter_json_array(chunks: Iterable[bytes]) -> Iterator[Any]:
    decoder = codecs.getincrementaldecoder("utf-8")("strict")
    json_decoder = json.JSONDecoder()
    iterator = iter(chunks)
    buffer = ""
    pos = 0
    received = 0
    eof = False
    deadline = time.monotonic() + TRANSFER_SECONDS

    def fill() -> bool:
        nonlocal buffer, pos, received, eof
        if time.monotonic() > deadline:
            raise ValueError("Catalogue transfer timed out")
        if eof:
            return False
        buffer = buffer[pos:]
        pos = 0
        try:
            chunk = next(iterator)
        except StopIteration:
            buffer += decoder.decode(b"", final=True)
            eof = True
            return bool(buffer)
        received += len(chunk)
        if received > MAX_TRANSFER_BYTES:
            raise ValueError("Catalogue transfer budget exceeded")
        buffer += decoder.decode(chunk)
        return True

    def skip_space() -> None:
        nonlocal pos
        while True:
            pos = _SPACE.match(buffer, pos).end()
            if pos < len(buffer) or not fill():
                return

    def take(char: str) -> bool:
        nonlocal pos
        skip_space()
        if pos < len(buffer) and buffer[pos] == char:
            pos += 1
            return True
        return False

    if not take("["):
        raise ValueError("Expected catalogue array")
    if not take("]"):
        while True:
            skip_space()
            # Provider catalogue entries are objects. Require that shape
            # before raw_decode so a scalar split at a chunk boundary cannot
            # be interpreted as a complete value.
            if pos >= len(buffer) or buffer[pos] != "{":
                raise ValueError("Expected catalogue object")
            while True:
                try:
                    row, end = json_decoder.raw_decode(buffer, pos)
                    if end - pos > MAX_RECORD_CHARS:
                        raise ValueError("Catalogue record budget exceeded")
                    pos = end
                    break
                except json.JSONDecodeError:
                    if len(buffer) - pos > MAX_RECORD_CHARS or not fill():
                        raise ValueError("Invalid or truncated catalogue record") from None
            if not isinstance(row, dict):
                raise ValueError("Expected catalogue object")
            yield row
            if take("]"):
                break
            if not take(","):
                raise ValueError("Invalid catalogue delimiter")
    skip_space()
    if pos != len(buffer) or not eof:
        raise ValueError("Unexpected trailing catalogue data")
