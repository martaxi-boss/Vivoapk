import hashlib
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "scripts"))
from check_public_web import TEXT_OPEN, TEXT_SCRIPT, check_text_script, analyze, git_blob, ANCHORS, OBSOLETE, OPEN, CLOSE, MAX_PAGE_BYTES, SCRIPT

POLYFIN = b'<script src="polyfin.js?v=fixture"></script>'

def page(source):
    return b"<html><head>" + POLYFIN + OPEN + source + CLOSE + b"</head></html>"

class PublicWebContractTests(unittest.TestCase):
    def setUp(self):
        self.source = b"\n".join(ANCHORS) + b"\n"

    def test_hosted_text_script(self):
        src = TEXT_SCRIPT.read_bytes()
        tag = TEXT_OPEN + src + CLOSE
        html = page(self.source).replace(b"</head>", tag + b"</head>")
        self.assertTrue(check_text_script(html, src)["pass"])
        for bad in (html.replace(tag, b""), html.replace(tag, tag + tag),
                    html.replace(tag, tag[:-1]), html.replace(tag, TEXT_OPEN + b" " + src + CLOSE),
                    html + bytes(MAX_PAGE_BYTES)):
            with self.subTest(length=len(bad)):
                self.assertFalse(check_text_script(bad, src)["pass"])

    def test_exact_bytes(self):
        self.assertTrue(analyze(page(self.source), self.source)["pass"])

    def test_current_native_source(self):
        source = SCRIPT.read_bytes()
        self.assertTrue(analyze(page(source), source)["pass"])

    def test_git_hash_includes_null_separator_and_byte_length(self):
        data = "legenda \u00e7".encode("utf-8")
        expected = hashlib.sha1(("blob %d" % len(data)).encode() + b"\x00" + data).hexdigest()
        self.assertEqual(git_blob(data), expected)

    def test_non_ascii_preserved(self):
        source = self.source + "S\u00e9ries\n".encode("utf-8")
        self.assertTrue(analyze(page(source), source)["pass"])

    def test_changed_line_endings_not_silently_normalized(self):
        result = analyze(page(self.source.replace(b"\n", b"\r\n")), self.source)
        self.assertFalse(result["pass"])
        self.assertFalse(result["exact_bytes"])

    def test_missing_marker(self):
        result = analyze(page(self.source).replace(OPEN, b"<script>"), self.source)
        self.assertEqual(result["marker_count"], 0)
        self.assertFalse(result["pass"])

    def test_duplicate_marker(self):
        self.assertFalse(analyze(page(self.source) + OPEN, self.source)["pass"])

    def test_missing_closing_tag(self):
        self.assertFalse(analyze(OPEN + self.source, self.source)["pass"])

    def test_missing_original_script(self):
        self.assertFalse(analyze(page(self.source).replace(POLYFIN, b""), self.source)["pass"])

    def test_same_anchors_but_different_source(self):
        self.assertFalse(analyze(page(self.source + b"// extra"), self.source)["pass"])

    def test_missing_anchor(self):
        result = analyze(page(self.source.replace(ANCHORS[0], b"")), self.source)
        self.assertIn(1, result["missing_anchor_indices"])
        self.assertFalse(result["pass"])

    def test_obsolete_selector_even_with_all_anchors(self):
        result = analyze(page(self.source + OBSOLETE), self.source)
        self.assertTrue(result["obsolete_selector"])
        self.assertFalse(result["pass"])

    def test_invalid_expected_source_is_not_accepted(self):
        source = b"bad"
        self.assertFalse(analyze(page(source), source)["pass"])

    def test_oversized_page(self):
        self.assertFalse(analyze(b"x" * (MAX_PAGE_BYTES + 1), self.source)["pass"])

if __name__ == "__main__":
    unittest.main()
