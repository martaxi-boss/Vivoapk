import unittest
from contextlib import contextmanager
from unittest.mock import patch

from pydantic import SecretStr

from app.schemas import CatalogKind, EntitlementState
from app.services.media_body import MediaReadError
from app.services.media_origin import AuthorizedMediaOrigin, MediaAsset
from app.services.private_file import MAX_WINDOW_BYTES, PrivateFileSession
from app.services.private_file_cursor import FiniteResponseCursor


class SourceResponses:
    def __init__(self, data=b"abcdefghijklmnop"):
        self.data, self.calls, self.closed = data, [], 0
        self.etag, self.bad_range, self.encoding = '"one"', False, None

    @contextmanager
    def __call__(self, source, headers, **kwargs):
        headers = dict(headers)
        start = int(headers[b"Range"].decode().split("=")[1].split("-")[0])
        last = min(int(headers[b"Range"].decode().split("-")[1]), len(self.data) - 1)
        self.calls.append((start, headers.get(b"If-Match")))
        parent = self

        class Response:
            status = 206
            headers = [
                (b"content-type", b"video/mp4"),
                (b"content-length", str(last - start + 1).encode()),
                (
                    b"content-range",
                    f"bytes {start + (1 if parent.bad_range else 0)}-{last}/{len(parent.data)}".encode(),
                ),
                (b"etag", parent.etag.encode()),
            ]

            def iter_stream(self):
                for pos in range(start, last + 1, 3):
                    yield parent.data[pos : min(pos + 3, last + 1)]

        response = Response()
        if self.encoding:
            response.headers.append((b"content-encoding", self.encoding.encode()))
        try:
            yield response
        finally:
            self.closed += 1


class CursorTests(unittest.TestCase):
    def setup_player(self):
        self.source = AuthorizedMediaOrigin(
            MediaAsset(CatalogKind.VOD, "10", "501"),
            "https://media.example.test",
            "synthetic-user",
            SecretStr("synthetic-only"),
            "mp4",
        )
        self.upstream = SourceResponses()
        self.now = 0.0
        patcher = patch("app.services.media_body._media_response", self.upstream)
        patcher.start()
        self.addCleanup(patcher.stop)
        self.cursor = FiniteResponseCursor(self.source, clock=lambda: self.now)
        self.player = PrivateFileSession(self.source, body_reader=self.cursor)
        self.checks = 0

        def active():
            self.checks += 1
            return EntitlementState.ACTIVE

        self.active = active

    def test_sequential_windows_reuse_response_and_check_twice(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        self.assertEqual(self.player.read(1, 4, entitlement=self.active).data, b"bcde")
        self.assertEqual(self.player.read(5, 4, entitlement=self.active).data, b"fghi")
        self.assertEqual(self.checks, 6)
        self.assertEqual(len(self.upstream.calls), 1)
        self.player.close()
        self.assertEqual(self.upstream.closed, 1)
        self.assertEqual(self.cursor.statistics()["pending_bytes"], 0)

    def test_seek_reconnects_and_preserves_validator(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        self.assertEqual(self.player.read(10, 3, entitlement=self.active).data, b"klm")
        self.assertEqual(self.player.read(0, 4, entitlement=self.active).data, b"abcd")
        self.assertEqual(self.upstream.calls, [(0, None), (10, b'"one"'), (0, b'"one"')])
        self.player.close()
        self.assertEqual(self.upstream.closed, 3)

    def test_before_read_denial_drops_pending_bytes_without_delivery(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        before = self.cursor.statistics()["bytes_consumed"]
        with self.assertRaises(MediaReadError):
            self.player.read(1, 2, entitlement=lambda: EntitlementState.DISABLED)
        self.assertEqual(self.cursor.statistics()["bytes_consumed"], before)
        self.assertTrue(self.cursor.statistics()["closed"])
        self.assertEqual(self.upstream.closed, 1)

    def test_after_read_denial_closes_held_response(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        calls = iter([EntitlementState.ACTIVE, EntitlementState.DISABLED])
        with self.assertRaises(MediaReadError):
            self.player.read(1, 3, entitlement=lambda: next(calls))
        self.assertTrue(self.cursor.statistics()["closed"])
        self.assertEqual(self.upstream.closed, 1)
        with self.assertRaises(MediaReadError):
            self.player.read(4, 2, entitlement=self.active)
        self.assertEqual(len(self.upstream.calls), 1)

    def test_response_change_on_seek_is_rejected(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        self.upstream.etag = '"two"'
        with self.assertRaises(MediaReadError):
            self.player.read(8, 2, entitlement=self.active)
        self.assertEqual(self.upstream.closed, 2)

    def test_expired_connection_reopens_at_exact_offset(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        self.now = 21
        self.assertEqual(self.player.read(1, 3, entitlement=self.active).data, b"bcd")
        self.assertEqual(self.upstream.calls, [(0, None), (1, b'"one"')])
        self.player.close()

    def test_bad_framing_or_encoding_never_delivers(self):
        for field, value in [("bad_range", True), ("encoding", "gzip")]:
            with self.subTest(field=field):
                self.setup_player()
                setattr(self.upstream, field, value)
                with self.assertRaises(MediaReadError):
                    self.player.probe(entitlement=self.active)
                self.assertEqual(self.cursor.statistics()["bytes_consumed"], 0)
                self.assertEqual(self.upstream.closed, 1)

    def test_window_bound_cannot_open_connection(self):
        self.setup_player()
        with self.assertRaises(MediaReadError):
            with self.cursor(
                self.source,
                range_header="bytes=0-1",
                max_bytes=MAX_WINDOW_BYTES + 1,
                max_seconds=30,
            ):
                pass
        self.assertEqual(self.upstream.calls, [])

    def test_response_boundary_reopens_without_mixing_bytes(self):
        self.setup_player()
        self.cursor.RESPONSE_BYTES = 8
        self.player.probe(entitlement=self.active)
        self.assertEqual(self.player.read(1, 4, entitlement=self.active).data, b"bcde")
        self.assertEqual(self.player.read(5, 4, entitlement=self.active).data, b"fghi")
        self.assertEqual([x[0] for x in self.upstream.calls], [0, 5])
        self.player.close()

    def test_eof_closes_response_and_later_seek_still_works(self):
        self.setup_player()
        self.player.probe(entitlement=self.active)
        self.assertEqual(self.player.read(1, 15, entitlement=self.active).data, b"bcdefghijklmnop")
        self.assertFalse(self.cursor.statistics()["connected"])
        self.assertEqual(self.player.read(0, 4, entitlement=self.active).data, b"abcd")
        self.player.close()


if __name__ == "__main__":
    unittest.main()
