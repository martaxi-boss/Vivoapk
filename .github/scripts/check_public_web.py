"""Read-only public HTTP contract. No credentials, administrative routes or VPS access."""
import hashlib
import json
from pathlib import Path
import ssl
import sys
import urllib.error
import urllib.request

PUBLIC_URL = "https://serveriptv.duckdns.org/web/index.html"
SCRIPT = Path("third_party/polyfin-core/internal/server/vivoapk-channels-web.js")
MAX_PAGE_BYTES = 4 * 1024 * 1024
OPEN = b'<script id="vivoapkChannelsOnly">'
CLOSE = b"</script>"
ANCHORS = (
    b"#liveTvPage .itemsContainer",
    b"#moviesPage .itemsContainer",
    b"#tvshowsPage .itemsContainer",
    b"material-icons refresh vivoapkRefreshIcon",
    b"vivoapkMenuRefreshLabel",
    b"5a1aae4eabbb2de82c7e488497782037",
    b"aad3bfa7d3a34b03830bccaec181b580",
    b"d9302225c89abe64b6ea9613205cc749",
    b".cardFooter{display:none!important}",
    b"vivoapkHomeTilesStyle",
    b"data-vivoapk-brand-loaded",
    b"window.MutationObserver",
    b"function observeHome",
)
OBSOLETE = b".cardBox:has("

def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode("ascii") + bytes([0]) + data).hexdigest()

def analyze(page, source):
    expected = git_blob(source)
    out = {
        "expected_git_blob": expected,
        "expected_bytes": len(source),
        "response_bytes": len(page),
        "marker_count": page.count(OPEN),
        "original_polyfin_script": b"polyfin.js?v=" in page,
        "source_missing_anchor_indices": [i for i, a in enumerate(ANCHORS, 1) if a not in source],
        "source_obsolete_selector": OBSOLETE in source,
    }
    out["pass"] = False
    if len(page) > MAX_PAGE_BYTES or out["marker_count"] != 1:
        return out
    remainder = page.split(OPEN, 1)[1]
    if CLOSE not in remainder:
        return out
    actual = remainder.split(CLOSE, 1)[0]
    out.update(
        actual_git_blob=git_blob(actual),
        actual_sha256=hashlib.sha256(actual).hexdigest(),
        actual_bytes=len(actual),
        exact_bytes=actual == source,
        missing_anchor_indices=[i for i, a in enumerate(ANCHORS, 1) if a not in actual],
        obsolete_selector=OBSOLETE in actual,
    )
    out["pass"] = (
        out["exact_bytes"] and out["original_polyfin_script"]
        and not out["missing_anchor_indices"] and not out["obsolete_selector"]
        and not out["source_missing_anchor_indices"] and not out["source_obsolete_selector"]
    )
    return out

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None

def public_page():
    context = ssl.create_default_context()
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({}),
        urllib.request.HTTPSHandler(context=context),
        NoRedirect(),
    )
    request = urllib.request.Request(
        PUBLIC_URL,
        headers={
            "User-Agent": "VivoAPK-Public-Contract/1.0",
            "Accept": "text/html",
            "Accept-Encoding": "identity",
            "Cache-Control": "no-cache",
        },
    )
    with opener.open(request, timeout=15) as response:
        if response.status != 200 or response.geturl() != PUBLIC_URL:
            raise ValueError("unexpected response status or location")
        if response.headers.get_content_type() != "text/html":
            raise ValueError("unexpected response type")
        if response.headers.get("Content-Encoding", "identity").lower() != "identity":
            raise ValueError("unexpected content encoding")
        page = response.read(MAX_PAGE_BYTES + 1)
        if len(page) > MAX_PAGE_BYTES:
            raise ValueError("public response too large")
        return page

TEXT_SCRIPT = SCRIPT.with_name("vivoapk-text-web.js")
TEXT_OPEN = b'<script id="vivoapkWebText">'


def check_text_script(page, expected):
    tail = page.partition(TEXT_OPEN)[2]
    actual, close, _ = tail.partition(CLOSE)
    return {
        "bytes": len(actual),
        "sha256": hashlib.sha256(actual).hexdigest(),
        "git_blob": git_blob(actual),
        "pass": bool(expected and close and len(page) <= MAX_PAGE_BYTES
                     and page.count(TEXT_OPEN) == 1 and actual == expected),
    }


def main():
    try:
        source = SCRIPT.read_bytes()
        page = public_page()
        result = analyze(page, source)
        result["web_text"] = check_text_script(page, TEXT_SCRIPT.read_bytes())
        result["pass"] = result["pass"] and result["web_text"]["pass"]
    except (OSError, ValueError, urllib.error.URLError, ssl.SSLError) as exc:
        # Never output the page, headers, request URL parameters or exception text.
        result = {"pass": False, "error_type": type(exc).__name__}
    result["scope"] = "PUBLIC_HTTPS_ONLY"
    result["local_vps"] = "NOT_RUN"
    result["physical_client_acceptance"] = "NOT_RUN"
    print(json.dumps(result, sort_keys=True))
    print("VIVOAPK_PUBLIC_WEB=" + ("PASS" if result["pass"] else "FAIL"))
    return 0 if result["pass"] else 1

if __name__ == "__main__":
    sys.exit(main())
