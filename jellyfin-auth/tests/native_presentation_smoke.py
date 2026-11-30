"""Real disposable Jellyfin native presentation test; synthetic accounts only.

This gate certifies native entity/view ownership, not media or visual quality.
The production flag must stay off until the separate playback/artwork gates pass.
"""
import io
import json
import os
import re
from pathlib import Path
import shutil
import subprocess
import threading
import time
from urllib.parse import parse_qsl, urlencode, urlsplit

import jellyfin_12_4_smoke as fixture

MEDIA_MODE = os.environ.get("VIVOAPK_NATIVE_PRESENTATION_MEDIA", "")
PROGRESSIVE = os.environ.get("VIVOAPK_NATIVE_PROGRESSIVE") == "1"
if PROGRESSIVE and MEDIA_MODE != "finite":
    raise RuntimeError("Progressive fixture requires finite mode")

check_media_modes = ("", "finite", "live")
if MEDIA_MODE not in check_media_modes:
    raise RuntimeError("Unknown native presentation media fixture")


class NativeBackendHandler(fixture.BackendHandler):
    """Adds bounded synthetic artwork/EPG to the existing two-owner fixture."""
    def handle(self):
        original = self.rfile
        line = original.readline(1500)
        headers = []
        values = {}
        while True:
            header = original.readline(4096)
            headers.append(header)
            if header in (b"\r\n", b""):
                break
            key, _, value = header.partition(b":")
            values[key.lower().strip()] = value.strip()
        length = int(values.get(b"content-length", b"0"))
        if not 0 < length < 4096:
            return
        body = original.read(length)
        route = line.split(b" ")[1]
        if (route == b"/v1/catalog/category-items"
                and self.server.fail_native_live and json.loads(body).get("kind") == "live"):
            self.wfile.write(b"HTTP/1.1 503 Service Unavailable\r\nContent-Type: application/json\r\nContent-Length: 2\r\nConnection: close\r\n\r\n{}")
            return
        if route not in (b"/v1/catalog/artwork", b"/v1/catalog/epg", b"/v1/catalog/details"):
            self.rfile = io.BytesIO(line + b"".join(headers) + body)
            destination = self.wfile
            expanded = route == b"/v1/catalog/category-items" and json.loads(body).get("kind") == "vod"
            if expanded:
                self.wfile = io.BytesIO()
            try:
                super().handle()
                if expanded:
                    response = self.wfile.getvalue()
                    head, _, content = response.partition(b"\r\n\r\n")
                    if head.startswith(b"HTTP/1.1 200 "):
                        data = json.loads(content)
                        original_item = data["items"][0]
                        data["items"] = [dict(original_item, id=str(self.server.movie_start + i),
                            title=original_item["title"] + self.server.movie_revision + (" " + str(i) if i else ""))
                            for i in range(self.server.movie_count)]
                        content = json.dumps(data).encode()
                        response = b"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: " + str(len(content)).encode() + b"\r\nConnection: close\r\n\r\n" + content
                    if self.server.fail_native_vod:
                        self.server.failed_native_vod_requests += 1
                        response = b"HTTP/1.1 503 Service Unavailable\r\nContent-Length: 2\r\nConnection: close\r\n\r\n{}"
                    destination.write(response)
            finally:
                self.rfile = original
                self.wfile = destination
            return
        payload = json.loads(body)
        auth = values.get(b"authorization", b"")
        a = auth == ("Bearer " + self.server.tokens["a"]).encode()
        b = auth == ("Bearer " + self.server.tokens["b"]).encode()
        category = payload.get("category_id")
        allowed = ("10", "11", "110", "210") if a else ("20", "21", "120", "220")
        if not (a or b) or category not in allowed:
            status, content, mime = b"401 Unauthorized", b"{}", b"application/json"
        elif route == b"/v1/catalog/artwork":
            status, content, mime = b"200 OK", self.server.artwork[payload["kind"]], b"image/png"
        elif route == b"/v1/catalog/details":
            status, mime = b"200 OK", b"application/json"
            content = json.dumps({"overview": "Sinopse autorizada " + ("Azul" if a else "Verde"),
                "production_year": 2024, "runtime_ticks": 120000000}).encode()
        else:
            start = int(time.time()) // 3600 * 3600
            content = json.dumps({"stream_id": payload["stream_id"], "programmes": [{
                "title": "Programa " + ("Azul" if a else "Verde") + " " + payload["stream_id"],
                "start_timestamp": start, "end_timestamp": start + 3600,
            }]}).encode()
            status, mime = b"200 OK", b"application/json"
        self.wfile.write(b"HTTP/1.1 " + status + b"\r\nContent-Type: " + mime
                         + b"\r\nContent-Length: " + str(len(content)).encode()
                         + b"\r\nConnection: close\r\n\r\n" + content)


def check(value, message):
    if not value:
        raise RuntimeError(message)


def exercise_native_durability(accounts, collected, admin, query, restart, snapshot_roundtrip):
    """Use the real scan/restart paths without re-login or re-index repair."""
    owner = accounts[0][0]
    channel = next(x for x in collected[0] if x["Type"] == "TvChannel")
    favorite = "/Users/" + owner["User"]["Id"] + "/FavoriteItems/" + channel["Id"]
    check(fixture.request("POST", favorite, token=owner["AccessToken"])[0] in (200, 204),
          "Cannot favorite native channel")

    def verify(phase):
        for index, (account, label) in enumerate(accounts):
            uid = account["User"]["Id"]
            items = query(account, "/Items?" + urlencode({"UserId": uid, "Recursive": "true",
                "IncludeItemTypes": "Movie,Series,Season,Episode"}))
            channels = query(account, "/LiveTv/Channels?UserId=" + uid)
            expected = {x["Id"] for x in collected[index] if x["Type"] in ("Movie", "Series", "Season", "Episode", "TvChannel")}
            check({x["Id"] for x in items + channels} == expected,
                  "Native identities changed after " + phase)
            check(all(label in x["Name"] or x["Type"] == "Season" for x in items + channels),
                  "Foreign items after " + phase)
            for foreign in collected[1 - index]:
                check(fixture.request("GET", "/Users/" + uid + "/Items/" + foreign["Id"],
                    token=account["AccessToken"])[0] in (401, 403, 404),
                    "Foreign direct ID after " + phase)
            favorites = query(account, "/LiveTv/Channels?" + urlencode({"UserId": uid, "IsFavorite": "true"}))
            check({x["Id"] for x in favorites} == ({channel["Id"]} if index == 0 else set()),
                  "Favorites not private or durable after " + phase)
        print("NATIVE_" + phase.upper() + "_IDENTITIES_POLICIES_FAVORITES=PASS", flush=True)

    code, tasks = fixture.request("GET", "/ScheduledTasks", token=admin["AccessToken"])
    check(code == 200, "Cannot read scan task")
    scan = next(t for t in tasks if t["Key"] == "RefreshLibrary")
    before = scan.get("LastExecutionResult")
    check(fixture.request("POST", "/Library/Refresh", token=admin["AccessToken"])[0] in (200, 204),
          "Cannot start native scan")
    for _ in range(240):
        code, task = fixture.request("GET", "/ScheduledTasks/" + scan["Id"], token=admin["AccessToken"])
        if code == 200 and task.get("State") == "Idle" and task.get("LastExecutionResult") != before:
            check(task["LastExecutionResult"].get("Status") == "Completed", "Native scan failed")
            break
        time.sleep(0.25)
    else:
        raise RuntimeError("No new completed native scan")
    verify("scan")
    restart()
    verify("restart")

    def change_disposable_state():
        # Change actual native user state through the official API. The
        # snapshot must restore these DB records together with the item index.
        check(fixture.request("DELETE", favorite, token=owner["AccessToken"])[0] in (200, 204),
              "Cannot change disposable favorite for rollback")
        other = accounts[1][0]
        code, user = fixture.request("GET", "/Users/" + other["User"]["Id"], token=admin["AccessToken"])
        check(code == 200, "Cannot read disposable policy for rollback")
        policy = user["Policy"]
        policy["IsDisabled"] = True
        check(fixture.request("POST", "/Users/" + other["User"]["Id"] + "/Policy", policy,
              token=admin["AccessToken"])[0] in (200, 204), "Cannot change disposable rollback policy")

    snapshot_roundtrip(change_disposable_state)
    verify("metadata_rollback")


def capture_native_client(base, account, views):
    """Drive the shipped official web client through its real login/cards."""
    from playwright.sync_api import sync_playwright

    output = base / "browser"
    output.mkdir()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True)
        for name, viewport in (("desktop", {"width": 1365, "height": 900}),
                               ("mobile", {"width": 390, "height": 844})):
            options = {"viewport": viewport, "locale": "pt-PT", "timezone_id": "Europe/Lisbon"}
            if name == "mobile":
                # A narrow desktop window retains desktop interaction/layout
                # rules. Emulate an actual touch/Android browser for phone QA.
                options.update(is_mobile=True, has_touch=True, device_scale_factor=1,
                    user_agent=playwright.devices["Pixel 7"]["user_agent"])
            page = browser.new_page(**options)
            errors = []
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.goto("http://127.0.0.1:8096/web/index.html", wait_until="domcontentloaded")
            page.wait_for_timeout(1800)
            page.screenshot(path=str(output / (name + "-initial.png")), full_page=True)
            if page.locator("#txtServerHost").is_visible():
                page.locator("#txtServerHost").fill("http://127.0.0.1:8096")
                page.locator(".addServerForm button[type=submit]").click()
            page.locator("#loginPage").wait_for(timeout=30000)
            if not page.locator("#txtManualName").is_visible():
                page.locator(".btnManual").click()
            page.locator("#txtManualName").fill("synthetic-mega-user")
            page.locator("#txtManualPassword").fill("synthetic-mega-password")
            page.locator(".manualLoginForm button[type=submit]").click()
            page.get_by_text("Filmes", exact=True).filter(visible=True).first.wait_for(timeout=30000)
            page.screenshot(path=str(output / (name + "-home.png")), full_page=True)
            home = page.url
            for kind, title in (("movies", "Filme Azul"), ("tvshows", "Série Azul"),
                                ("livetv", "Canal CI Azul")):
                if page.url != home:
                    page.goto(home, wait_until="domcontentloaded")
                view = next(v for v in views if v.get("CollectionType") == kind)
                link = page.locator('a[href*="livetv"]:visible' if kind == "livetv" else
                                    'a[href*="' + view["Id"] + '"]:visible').first
                link.wait_for(timeout=15000)
                link.click()
                if kind == "livetv":
                    # Modern Jellyfin selects library views from this real menu;
                    # it does not render ARIA tabs. Keep the shipped client intact.
                    page.locator('button[aria-controls="library-view-menu"]:visible').click()
                    page.get_by_role("menuitem", name="Canais", exact=True).click()
                page.wait_for_timeout(1800)
                page.screenshot(path=str(output / (name + "-" + kind + "-loaded.png")), full_page=True)
                print("NATIVE_CLIENT_PAGE=" + json.dumps({"screen": kind,
                    "text": page.locator("body").inner_text()[:1800]}), flush=True)
                # Native channel cards include their channel number in the label.
                card_title = re.compile(r"^\d+ " + re.escape(title) + r"$") if kind == "livetv" else title
                page.get_by_text(card_title, exact=True).filter(visible=True).first.wait_for(timeout=20000)
                page.mouse.move(0, 0)
                page.screenshot(path=str(output / (name + "-" + kind + ".png")))
                if kind == "tvshows":
                    page.get_by_text(title, exact=True).filter(visible=True).first.click()
                    page.get_by_text("Sinopse autorizada Azul", exact=True).filter(visible=True).first.wait_for(timeout=20000)
                    page.get_by_text("Temporada 1", exact=True).filter(visible=True).first.wait_for(timeout=20000)
                    page.screenshot(path=str(output / (name + "-series-detail.png")))
                    page.get_by_text("Temporada 1", exact=True).filter(visible=True).first.click()
                    page.wait_for_timeout(1500)
                    print("NATIVE_SEASON_PAGE=" + json.dumps({"url": page.url, "text": page.locator("body").inner_text()[:2500]}), flush=True)
                    page.screenshot(path=str(output / (name + "-season-loaded.png")), full_page=True)
                    page.get_by_text(re.compile(r"Episódio Azul")).filter(visible=True).first.wait_for(timeout=20000)
                    page.screenshot(path=str(output / (name + "-episodes.png")))
                if kind == "livetv":
                    page.locator('button[aria-controls="library-view-menu"]:visible').click()
                    page.get_by_role("menuitem", name="Guia TV", exact=True).click()
                    page.locator("#library-view-menu").wait_for(state="hidden")
                    page.get_by_text("Programa Azul 42", exact=True).filter(visible=True).first.wait_for(timeout=20000)
                    page.mouse.move(0, 0)
                    page.screenshot(path=str(output / (name + "-guide.png")))
            check(not errors, "Official web client page errors")
            page.close()
        browser.close()
    print("NATIVE_OFFICIAL_WEB_DESKTOP_MOBILE_CARDS=PASS", flush=True)


def exercise_native_revocation(accounts, collected, admin, mock):
    """Revoke and renew a subscription through the actual scheduled monitor."""
    token = admin["AccessToken"]
    code, tasks = fixture.request("GET", "/ScheduledTasks", token=token)
    check(code == 200, "Cannot inspect native entitlement task")
    task = next(t for t in tasks if t["Key"] == "VivoapkMegaEntitlementMonitor")
    route = "/ScheduledTasks/" + task["Id"]

    def run(status):
        for _ in range(120):
            _, current = fixture.request("GET", route, token=token)
            if current.get("State") == "Idle":
                break
            time.sleep(0.25)
        else:
            raise RuntimeError("Native entitlement task busy")
        previous = current.get("LastExecutionResult")
        mock.statuses["synthetic-mega-user-b"] = status
        check(fixture.request("POST", "/ScheduledTasks/Running/" + task["Id"], token=token)[0] in (200, 204),
              "Cannot trigger native entitlement check")
        for _ in range(120):
            _, current = fixture.request("GET", route, token=token)
            result = current.get("LastExecutionResult")
            if current.get("State") == "Idle" and result and result != previous:
                check(result.get("Status") == "Completed", "Native entitlement task failed")
                return
            time.sleep(0.25)
        raise RuntimeError("No completed native entitlement check")

    a, b = (x[0] for x in accounts)
    for status in ("EXPIRED", "DISABLED"):
        run(status)
        for item in collected[1]:
            code, _ = fixture.request("GET", "/Users/" + b["User"]["Id"] + "/Items/" + item["Id"], token=b["AccessToken"])
            check(code in (401, 403), "Revoked account retained native item access")
        check(fixture.request("GET", "/Users/Me", token=a["AccessToken"])[0] == 200,
              "Revocation affected other subscriber")
        run("ACTIVE")
        for item in collected[1]:
            code, restored = fixture.request("GET", "/Users/" + b["User"]["Id"] + "/Items/" + item["Id"], token=b["AccessToken"])
            check(code == 200 and restored.get("Id") == item["Id"], "Renewal lost native identity")
    print("NATIVE_EXPIRY_DISABLED_RENEWAL_IDENTITIES_TWO_OWNERS=PASS", flush=True)


def exercise_native_catalog_refresh(accounts, collected, query, mock):
    owner, label = accounts[0]
    uid = owner["User"]["Id"]
    endpoint = "/Items?" + urlencode({"UserId": uid, "Recursive": "true", "IncludeItemTypes": "Movie"})
    before = query(owner, endpoint)
    old_first = next(x for x in before if x["Name"] == "Filme Azul")
    other = accounts[1][0]
    other_route = "/Items?" + urlencode({"UserId": other["User"]["Id"], "Recursive": "true", "IncludeItemTypes": "Movie"})
    other_ids = {x["Id"] for x in query(other, other_route)}

    def login():
        code, account = fixture.request("POST", "/Users/AuthenticateByName", {
            "Username": "synthetic-mega-user", "Pw": "synthetic-mega-password"}, client_name="Jellyfin Android")
        check(code == 200 and account["User"]["Id"] == uid, "Catalogue refresh changed owner")
        accounts[0] = (account, label)
        return account

    mock.fail_native_vod = True
    owner = login()
    for _ in range(100):
        if mock.failed_native_vod_requests >= 2:
            break
        time.sleep(0.2)
    check(mock.failed_native_vod_requests >= 2, "Catalogue failure was not exercised")
    check({x["Id"] for x in query(owner, endpoint)} == {x["Id"] for x in before},
          "Failed supplier refresh removed known items")
    mock.fail_native_vod = False
    mock.movie_start += 1
    mock.movie_revision = " rev2"
    owner = login()
    for _ in range(160):
        current = query(owner, endpoint)
        if (len(current) == mock.movie_count and old_first["Id"] not in {x["Id"] for x in current}
                and all("rev2" in x["Name"] for x in current)):
            break
        time.sleep(0.25)
    check(len(current) == mock.movie_count and old_first["Id"] not in {x["Id"] for x in current}
          and all("rev2" in x["Name"] for x in current), "Catalogue refresh did not add rename and remove metadata")
    retained = {x["Id"] for x in before} - {old_first["Id"]}
    check(retained <= {x["Id"] for x in current}, "Catalogue refresh changed surviving native IDs")
    check({x["Id"] for x in query(other, other_route)} == other_ids, "Catalogue refresh changed other account")
    for item in current:
        check(fixture.request("GET", "/Users/" + other["User"]["Id"] + "/Items/" + item["Id"],
            token=other["AccessToken"])[0] in (401, 403, 404), "Refreshed item crossed owner boundary")
    print("NATIVE_CATALOGUE_FAILURE_PRESERVATION_ADD_RENAME_REMOVE_ISOLATION=PASS", flush=True)


def exercise_native_media(base, accounts, collected, private_backend, owner_only=None, catalogue_mock=None):
    """Consume original native PlaybackInfo/HLS routes and decode their bytes."""
    if PROGRESSIVE:
        from native_progressive_smoke import exercise
        return exercise(base, accounts, collected, private_backend, owner_only)
    profile = {"Name": "Native presentation fixture", "MaxStreamingBitrate": 80000000,
               "DirectPlayProfiles": [], "TranscodingProfiles": [{"Container": "ts",
                   "Type": "Video", "VideoCodec": "h264", "AudioCodec": "aac", "Protocol": "hls",
                   "Context": "Streaming", "MinSegments": 1, "SegmentLength": 3}]}
    for index, (account, _) in enumerate(accounts):
        if owner_only is not None and index != owner_only:
            continue
        origin_calls = len(private_backend.upstream.calls)
        file_calls = len(private_backend.file_upstream.calls)
        token = account["AccessToken"]
        other = accounts[1 - index][0]["AccessToken"]
        kind = "TvChannel" if MEDIA_MODE == "live" else "Movie" if index == 0 else "Episode"
        item = next(x for x in collected[index] if x["Type"] == kind and
                    (kind != "TvChannel" or x.get("ChannelNumber", x.get("Number")) == "1"))
        code, info = fixture.request("POST", "/Items/" + item["Id"] + "/PlaybackInfo", {
            "UserId": account["User"]["Id"], "IsPlayback": True, "AutoOpenLiveStream": True,
            "MaxStreamingBitrate": 80000000, "DeviceProfile": profile}, token=token, accept_encoding="gzip, deflate, br")
        sources = (info or {}).get("MediaSources", [])
        check(code == 200 and len(sources) == 1 and sources[0].get("TranscodingUrl"), "Native " + kind + " negotiation HTTP " + str(code))
        source = sources[0]
        serialized = json.dumps(info)
        check(not any(secret in serialized for secret in ("/vivoapk/", "private-hls-fixture", "fixture-private-password", "media.example.com")), "Native source leak")
        check(source["Id"].replace("-", "") == item["Id"].replace("-", ""), "Native media source identity changed")
        route = fixture.native_route("/", source["TranscodingUrl"], item["Id"])
        code, _ = fixture.request("POST", "/Sessions/Playing", {
            "ItemId": item["Id"], "MediaSourceId": source["Id"],
            "PlaySessionId": info["PlaySessionId"], "PositionTicks": 0,
            "CanSeek": kind != "TvChannel", "PlayMethod": "Transcode",
            "NowPlayingQueue": [{"Id": item["Id"], "PlaylistItemId": "native-hls-owned-entry"}]}, token=token)
        check(code in (200, 204), "Native presentation playback-start report rejected")
        started = time.monotonic()
        stock_window = MEDIA_MODE == "live" and os.environ.get("VIVOAPK_STOCK_LIVE_WINDOW") == "1"
        window_marker = "VIVOAPK_STOCK_LIVE_NATIVE_WINDOW_OPTIONS=PASS"
        before_window = (base / "logs/launch.log").read_text(errors="replace").count(window_marker) if stock_window else 0
        outage = MEDIA_MODE == "live" and os.environ.get("VIVOAPK_STOCK_LIVE_CATALOG_OUTAGE") == "1"
        marker = "VIVOAPK_NATIVE_LIVE_BOUND_SOURCE_REUSED=PASS"
        before_reuse = (base / "logs/launch.log").read_text(errors="replace").count(marker) if outage else 0
        if outage:
            check(catalogue_mock is not None, "Missing catalogue outage control")
            catalogue_mock.fail_native_live = True
        try:
            fixture.require_native_denial(route, token, other, "native_presentation_master")
            body = fixture.require_native_owner(route, token, "native_presentation_master")
            if b"#EXT-X-STREAM-INF" in body:
                relative = next(line for line in body.decode().splitlines() if line and not line.startswith("#"))
                route = fixture.native_route(route, relative, item["Id"])
                body = fixture.require_native_owner(route, token, "native_presentation_playlist")
            segments = fixture.parse_timed_segments(body)
            check(bool(segments), "Native presentation playlist has no segments")
            media = bytearray()
            for _, relative in segments[:2]:
                part = fixture.native_route(route, relative, item["Id"])
                fixture.require_native_denial(part, token, other, "native_presentation_segment")
                media.extend(fixture.require_native_owner(part, token, "native_presentation_segment"))
            if outage:
                check((base / "logs/launch.log").read_text(errors="replace").count(marker) > before_reuse,
                      "Bound live source continuation was not exercised")
                print("NATIVE_LIVE_CATALOGUE_OUTAGE_DURING_BOUND_PLAYBACK=PASS", flush=True)
        finally:
            if outage:
                catalogue_mock.fail_native_live = False
        decoded = subprocess.run([shutil.which("ffmpeg"), "-hide_banner", "-loglevel", "error", "-f", "mpegts",
                                  "-i", "pipe:0", "-map", "0:v:0", "-map", "0:a:0", "-f", "framemd5", "pipe:1"],
                                 input=bytes(media), capture_output=True, timeout=30)
        lines = decoded.stdout.decode().splitlines()
        video = sum(x.startswith("0,") for x in lines)
        audio = sum(x.startswith("1,") for x in lines)
        check(decoded.returncode == 0 and video >= 20 and audio >= 20, "Native " + kind + " decode")
        observed = list(private_backend.upstream.calls[origin_calls:]) + [
            call[0] for call in private_backend.file_upstream.calls[file_calls:]]
        client = fixture._SESSION_TEST_CLIENTS[token]
        expected_host = "tv.media.example.com" if any(x in client.lower() for x in ("tizen", "webos")) else "media.example.com"
        check(observed and all(urlsplit(url).hostname == expected_host for url in observed),
              "Native media selected the wrong authorized DNS family")
        first_segment = round(time.monotonic() - started, 3)
        if stock_window:
            check((base / "logs/launch.log").read_text(errors="replace").count(window_marker) > before_window,
                  "Native FFmpeg rolling arguments were not exercised")
            print("NATIVE_STOCK_LIVE_WINDOW_OPTIONS=PASS", flush=True)
            # One longer bounded fixture, using only existing native HLS routes.
            # Observe deletion by the original FFmpeg while it is still running.
            if index == 0 and owner_only is None:
                initial = {p for p in fixture.transcode_cache_files(base) if p.suffix.lower() == ".ts"}
                check(bool(initial), "No native live cache observed")
                deadline = time.monotonic() + 85
                latest_sequence = -1
                peak_count = len(initial)
                rolling = False
                while time.monotonic() < deadline:
                    current = fixture.require_native_owner(route, token, "stock_live_window_playlist")
                    seq = re.search(rb"(?m)^#EXT-X-MEDIA-SEQUENCE:(\d+)\r?$", current)
                    window = fixture.parse_timed_segments(current)
                    check(seq is not None and 0 < len(window) <= 12, "Unbounded native live playlist")
                    check(b"#EXT-X-PLAYLIST-TYPE:EVENT" not in current and b"#EXT-X-ENDLIST" not in current,
                          "Native live window is not rolling")
                    sequence = int(seq.group(1))
                    check(sequence >= latest_sequence, "Native live sequence regressed")
                    if sequence != latest_sequence:
                        latest_sequence = sequence
                        newest = fixture.native_route(route, window[-1][1], item["Id"])
                        latest_media = fixture.require_native_owner(newest, token, "stock_live_window_segment")
                        check(len(latest_media) >= 188, "Native rolling segment is empty")
                    code, _ = fixture.request("POST", "/Sessions/Playing/Progress", {
                        "ItemId": item["Id"], "MediaSourceId": source["Id"], "PlaySessionId": info["PlaySessionId"],
                        "PositionTicks": int((time.monotonic() - started) * 10000000),
                        "CanSeek": False, "PlayMethod": "Transcode", "IsPaused": False}, token=token)
                    check(code in (200, 204), "Native live window progress rejected")
                    current_files = {p for p in fixture.transcode_cache_files(base) if p.suffix.lower() == ".ts"}
                    peak_count = max(peak_count, len(current_files))
                    check(len(current_files) <= 26, "Native live cache exceeded segment window")
                    if sequence >= 16 and initial.isdisjoint(current_files):
                        late = subprocess.run([shutil.which("ffmpeg"), "-hide_banner", "-loglevel", "error", "-f", "mpegts",
                            "-i", "pipe:0", "-map", "0:v:0", "-map", "0:a:0", "-f", "framemd5", "pipe:1"],
                            input=latest_media, capture_output=True, timeout=30)
                        lines = late.stdout.decode().splitlines()
                        check(late.returncode == 0 and sum(x.startswith("0,") for x in lines) >= 10
                              and sum(x.startswith("1,") for x in lines) >= 10, "Native rolling late sample decode")
                        rolling = True
                        break
                    time.sleep(1)
                check(rolling, "Native FFmpeg did not remove initial live cache while playing")
                print("NATIVE_STOCK_LIVE_ROLLING_CACHE=" + json.dumps({"sequence":latest_sequence,
                      "peak_segments":peak_count,"initial_segments_removed":True,"late_sample_decoded":True}), flush=True)
        slow_reader = None
        if MEDIA_MODE == "finite":
            # Keep a >4MiB generated source's cached segment response under
            # real Unix-socket backpressure. Stop must cancel this OWN request,
            # rather than require that a user wait for its body to finish.
            slow_reader = fixture.Connection(fixture.DATAROOT / "run/jellyfin.sock")
            slow_route = fixture.safe_fixture_route(fixture.native_route(route, segments[0][1], item["Id"]), token)
            slow_reader.request("GET", slow_route, headers={
                "X-Emby-Token": token,
                "Authorization": 'MediaBrowser Client="' + fixture._SESSION_TEST_CLIENTS[token]
                    + '", Device="CI", DeviceId="' + fixture._SESSION_TEST_DEVICES[token]
                    + '", Version="1.0.0", Token="' + token + '"'})
            slow_response = slow_reader.getresponse()
            check(slow_response.status == 200, "Cannot exercise native HLS Stop with pending body")
            time.sleep(.1)
        began_stop = time.monotonic()
        code, _ = fixture.request("POST", "/Sessions/Playing/Stopped", {
            "ItemId": item["Id"], "MediaSourceId": source["Id"],
            "PlaySessionId": info["PlaySessionId"], "PositionTicks": 10000000}, token=token)
        if slow_reader is not None:
            slow_reader.close()
            drains = re.findall(r"VIVOAPK_PRIVATE_NATIVE_STOP_DRAIN active=(\d+)",
                (base / "logs/launch.log").read_text(errors="replace"))
            check(any(int(value) > 0 for value in drains), "Native pending-request Stop branch was not exercised")
        if code not in (200, 204):
            # Fixed diagnostics only; never dump native URLs, tokens or raw logs.
            log_text = (base / "logs/launch.log").read_text(errors="replace")
            reasons = re.findall(r"VIVOAPK_PRIVATE_NATIVE_STOP_REFUSED=([a-z_]+)", log_text)
            job_states = re.findall(r"STOP_REFUSED=job_source exited=(True|False) observed=(True|False) sourceMissing=(True|False)", log_text)
            print("NATIVE_PRESENTATION_STOP_DIAGNOSTIC=" + json.dumps({
                "kind": kind, "status": code,
                "guard": getattr(fixture.request, "last_headers", {}).get("x-vivoapk-playback-guard"),
                "active_backend_sessions": private_backend.count(),
                "cache_file_count": len(fixture.transcode_cache_files(base)),
                "refusal_stages": reasons[-8:],
                "job_states": job_states[-4:],
                # Jellyfin intentionally omits exception types/stacks for I/O.
                # Classify only these fixed messages; never print arbitrary text.
                "broken_pipe_logged": "Error processing request: Broken pipe" in log_text,
                "closed_pipe_logged": "Error processing request: Cannot access a closed pipe" in log_text,
                "exception_types": sorted(set(re.findall(
                    r"\b(?:System|Microsoft|Jellyfin|MediaBrowser|Emby)\.[A-Za-z0-9_.]*Exception\b",
                    log_text[-16000:]))),
                "exception_methods": re.findall(
                    r"\bat ((?:System|Microsoft|Jellyfin|MediaBrowser|Emby)\.[A-Za-z0-9_.+`<>]+)\(",
                    log_text[-16000:])[-40:],
            }, sort_keys=True), flush=True)
        check(code in (200, 204), "Native presentation Stop rejected")
        for _ in range(30):
            if not fixture.transcode_cache_files(base) and private_backend.count() == 0:
                break
            time.sleep(0.2)
        check(not fixture.transcode_cache_files(base) and private_backend.count() == 0, "Native presentation cache/grant cleanup")
        print("NATIVE_PRESENTATION_MEDIA=" + json.dumps({"kind": kind, "video_frames": video, "audio_frames": audio,
              "through_first_sample_seconds": first_segment, "stop_seconds": round(time.monotonic() - began_stop, 3),
              "closed_pipe_recoveries_observed": (base / "logs/launch.log").read_text(errors="replace").count(
                  "VIVOAPK_NATIVE_STOP_CLOSED_PIPE_HANDLED=PASS")}), flush=True)
    print("NATIVE_PRESENTATION_" + MEDIA_MODE.upper() + "_PLAYBACK_AND_CLEANUP=PASS", flush=True)


def main():
    base = Path(os.environ["RUNNER_TEMP"]) / "vivoapk-native-presentation"
    check(not base.exists(), "Use a fresh disposable presentation directory")
    fixture.DATAROOT = base / "data"
    for path in (fixture.DATAROOT / "run", base / "cache", base / "config", base / "logs"):
        path.mkdir(parents=True, exist_ok=True)
    plugin = fixture.DATAROOT / "plugins/VivoAPK Mega OTT Auth_0.1.0.0"
    plugin.mkdir(parents=True)
    source = Path("jellyfin-auth/Vivoapk.Jellyfin.Auth")
    shutil.copy2(source / "bin/Release/net10.0/Jellyfin.Plugin.VivoapkMegaAuth.dll", plugin)
    shutil.copy2(source / "meta.json", plugin)
    configs = fixture.DATAROOT / "plugins/configurations"
    configs.mkdir(parents=True)
    (configs / "Jellyfin.Plugin.VivoapkMegaAuth.xml").write_text(
        "<PluginConfiguration><Enabled>true</Enabled>"
        "<ProvisionPrivateLibraries>true</ProvisionPrivateLibraries>"
        "<PilotLiveChannels>true</PilotLiveChannels>"
        "<CategoryNavigation>true</CategoryNavigation>"
        "<MonitorEntitlements>true</MonitorEntitlements>"
        "<NativePresentation>true</NativePresentation><NativePrivatePlayback>"
        + ("true" if MEDIA_MODE else "false") + "</NativePrivatePlayback><NativeProgressivePlayback>"
        + ("true" if PROGRESSIVE else "false") + "</NativeProgressivePlayback></PluginConfiguration>")
    fixture.MOCK.parent.mkdir(parents=True, exist_ok=True)
    check(not fixture.MOCK.exists(), "Never overwrite a running backend socket")
    mock = fixture.BackendServer(str(fixture.MOCK), NativeBackendHandler)
    mock.category_item_calls = 0
    mock.movie_count = int(os.environ.get("VIVOAPK_NATIVE_MOVIES", "1"))
    mock.movie_start = 501
    mock.movie_revision = ""
    mock.fail_native_vod = False
    mock.fail_native_live = False
    mock.failed_native_vod_requests = 0
    check(1 <= mock.movie_count <= 1000, "Invalid native catalogue fixture size")
    mock.tokens = {"a": "ci-session-a", "b": "ci-session-b"}
    mock.provider_origin = "http://127.0.0.1:29998"
    mock.provider_origin_tv = "http://localhost:29998"
    mock.statuses = {"synthetic-mega-user": "ACTIVE", "synthetic-mega-user-b": "ACTIVE"}
    private_backend = None
    if MEDIA_MODE:
        from private_backend_fixture import PrivateBackend
        private_backend = PrivateBackend(base, mock.statuses, finite=MEDIA_MODE == "finite", live=MEDIA_MODE == "live", native_dns_families=True)
        mock.tokens = private_backend.tokens
        mock.provider_origin = "https://media.example.com"
        mock.provider_origin_tv = "https://tv.media.example.com"
    mock.artwork = {}
    for kind, label, size, color in (("live", "TV", "256x144", "0x16394A"),
                                     ("vod", "FILME", "200x300", "0x5B3141"),
                                     ("series", "SERIE", "200x300", "0x38315B")):
        path = base / (kind + ".png")
        subprocess.run([shutil.which("ffmpeg"), "-hide_banner", "-loglevel", "error", "-y",
                        "-f", "lavfi", "-i", "color=c=" + color + ":s=" + size,
                        "-vf", "drawtext=text='" + label + "':fontcolor=white:fontsize=25:x=(w-text_w)/2:y=(h-text_h)/2",
                        "-frames:v", "1", "-threads", "1", str(path)], check=True, timeout=20)
        mock.artwork[kind] = path.read_bytes()
    monitor = fixture.MOCK.parent / "entitlement-monitor.key"
    check(not monitor.exists(), "Never overwrite a running monitor key")
    monitor.write_text("synthetic-private-monitor-key-1234567890")
    threading.Thread(target=mock.serve_forever, daemon=True).start()
    env = os.environ.copy()
    env.update({"JELLYFIN_Kestrel__Socket": "true",
                "JELLYFIN_Kestrel__SocketPath": str(fixture.DATAROOT / "run/jellyfin.sock"),
                "JELLYFIN_Kestrel__SocketPermissions": "0660"})
    if MEDIA_MODE:
        env.update({"VIVOAPK_NATIVE_PRIVATE_PLAYBACK": "1",
                    "VIVOAPK_PRIVATE_MEDIA_SOCKET": "/srv/projects/Vivoapk/run/private-hls-fixture.sock",
                    "VIVOAPK_PRIVATE_MEDIA_KEY_FILE": "/srv/projects/Vivoapk/run/private-hls-fixture.key",
                    "VIVOAPK_PRIVATE_FFPROBE": shutil.which("ffprobe")})
    log = (base / "logs/launch.log").open("w")
    process = subprocess.Popen([
        os.environ["JELLYFIN_TEST_BINARY"], "--datadir", str(fixture.DATAROOT),
        "--cachedir", str(base / "cache"), "--configdir", str(base / "config"),
        "--logdir", str(base / "logs"), "--webdir", os.environ["JELLYFIN_TEST_WEB"],
        "--ffmpeg", shutil.which("ffmpeg"), "--service"], env=env, stdout=log, stderr=log)
    request = fixture.request
    try:
        for _ in range(70):
            check(process.poll() is None, "Disposable Jellyfin exited during startup")
            try:
                code, info = request("GET", "/System/Info/Public")
                if code == 200 and isinstance(info, dict) and str(info.get("Version", "")).startswith("12.4.") \
                        and request("GET", "/Startup/User")[0] == 200:
                    break
            except (OSError, ValueError):
                pass
            time.sleep(1)
        code, _ = request("POST", "/Startup/User", {"Name": "ci-admin", "Password": "synthetic-admin-password"})
        check(code in (200, 204), "Startup user HTTP " + str(code))
        check(request("POST", "/Startup/Complete", {})[0] in (200, 204), "Startup completion")
        code, admin = request("POST", "/Users/AuthenticateByName", {"Username": "ci-admin", "Pw": "synthetic-admin-password"})
        check(code == 200, "Admin authentication")
        accounts = []
        for name, password, client, label in (
            ("synthetic-mega-user", "synthetic-mega-password", "Jellyfin Android", "Azul"),
            ("synthetic-mega-user-b", "synthetic-mega-password-b", "Jellyfin Tizen", "Verde"),
        ):
            begin = time.monotonic()
            code, account = request("POST", "/Users/AuthenticateByName", {"Username": name, "Pw": password}, client_name=client)
            check(code == 200 and account.get("AccessToken"), "Subscriber authentication HTTP " + str(code))
            accounts.append((account, label))
            print("NATIVE_LOGIN_SECONDS=" + str(round(time.monotonic() - begin, 3)), flush=True)

        def query(account, endpoint):
            # The shared fixture deliberately caps response bytes. Exercise
            # native pagination instead of truncating a large JSON response.
            path, _, parameters = endpoint.partition("?")
            parameters = dict(parse_qsl(parameters))
            items = []
            while True:
                page = dict(parameters, Limit=64, StartIndex=len(items))
                code, data = request("GET", path + "?" + urlencode(page), token=account["AccessToken"])
                check(code == 200 and isinstance(data, dict), "Native query failed: " + path + " HTTP " + str(code))
                rows = data.get("Items", [])
                items.extend(rows)
                if not rows or len(items) >= data.get("TotalRecordCount", len(items)):
                    return items

        collected = []
        for account, label in accounts:
            uid = account["User"]["Id"]
            for _ in range(40):
                items = query(account, "/Items?" + urlencode({"UserId": uid, "Recursive": "true", "IncludeItemTypes": "Movie,Series,Season,Episode", "Fields": "Tags,Path"}))
                channels = query(account, "/LiveTv/Channels?UserId=" + uid)
                if {x["Type"] for x in items} >= {"Movie", "Series", "Season", "Episode"} and len(channels) == 7 and sum(x["Type"] == "Movie" for x in items) == mock.movie_count:
                    break
                time.sleep(0.5)
            if not ({x["Type"] for x in items} >= {"Movie", "Series", "Season", "Episode"}):
                print("NATIVE_OWNER_ITEMS=" + json.dumps([{k: x.get(k) for k in ("Name", "Type", "ParentId", "Tags", "Path")} for x in items]), flush=True)
                print("NATIVE_OWNER_VIEWS=" + json.dumps(query(account, "/Users/" + uid + "/Views")), flush=True)
                print("NATIVE_ADMIN_ITEMS=" + json.dumps(query(admin, "/Items?Recursive=true&IncludeItemTypes=Movie,Series,Season,Episode,TvChannel&Fields=Tags,Path,ParentId")), flush=True)
            check({x["Type"] for x in items} >= {"Movie", "Series", "Season", "Episode"}, "Native movie/series hierarchy missing")
            check(len(channels) == 7, "Native live channels missing or foreign channels visible")
            check(all(not any(t.startswith("vivoapk-") for t in x.get("Tags", [])) for x in items),
                  "Internal isolation labels visible to subscriber")
            first_item = next(x for x in items if x["Type"] == "Movie")
            code, internal = request("GET", "/Users/" + admin["User"]["Id"] + "/Items/" + first_item["Id"], token=admin["AccessToken"])
            check(code == 200 and "vivoapk-native-v1" in internal.get("Tags", []), "Persisted native permission tags missing")
            check(sum(x["Type"] == "Movie" for x in items) == mock.movie_count, "Native catalogue continuation lost movies")
            check(all(label in x["Name"] or x["Type"] == "Season" for x in items + channels), "Foreign catalogue visible")
            series = next(x for x in items if x["Type"] == "Series")
            seasons = query(account, "/Shows/" + series["Id"] + "/Seasons?UserId=" + uid)
            episodes = query(account, "/Shows/" + series["Id"] + "/Episodes?UserId=" + uid)
            check(len(seasons) == 1 and len(episodes) == 1 and label in episodes[0]["Name"], "Native series navigation failed")
            views = query(account, "/Users/" + uid + "/Views")
            check({x.get("CollectionType") for x in views} >= {"movies", "tvshows", "livetv"}, "Native views missing")
            for view in (x for x in views if x.get("CollectionType") in ("movies", "tvshows")):
                # Native movie/show screens request their concrete item kind;
                # a generic recursive query can also include the physical root.
                children = query(account, "/Items?" + urlencode({"UserId": uid, "ParentId": view["Id"], "Recursive": "true",
                    "IncludeItemTypes": "Movie" if view.get("CollectionType") == "movies" else "Series"}))
                print("NATIVE_COLLECTION_CHILDREN=" + json.dumps({"collection": view.get("CollectionType"), "children": [{"name": x.get("Name"), "type": x.get("Type")} for x in children]}), flush=True)
                check(children and all(label in x["Name"] or x["Type"] == "Season" for x in children), "Native collection view empty or foreign")
            collected.append(items + channels)
            print("NATIVE_ENTITY_COUNTS=" + json.dumps({kind: sum(x["Type"] == kind for x in items + channels) for kind in ("Movie", "Series", "Season", "Episode", "TvChannel")}), flush=True)
            for _ in range(40):
                programmes = query(account, "/LiveTv/Programs?UserId=" + uid)
                cards = query(account, "/Items?" + urlencode({"UserId": uid, "Recursive": "true", "IncludeItemTypes": "Movie,Series", "Fields": "Overview"}))
                if len(programmes) == 7 and all(x.get("ImageTags", {}).get("Primary") and x.get("Overview") == "Sinopse autorizada " + label for x in cards):
                    break
                time.sleep(0.5)
            check(len(programmes) == 7 and all(label in x["Name"] for x in programmes), "Native programme guide missing or foreign")
            check(all(x.get("ImageTags", {}).get("Primary") for x in cards), "Native artwork missing")
            check(all(x.get("Overview") == "Sinopse autorizada " + label and x.get("ProductionYear") == 2024 for x in cards), "Native movie/show information missing")
            collected[-1].extend(programmes)
            print("NATIVE_ARTWORK_GUIDE_TWO_OWNERS=PASS", flush=True)
        if mock.movie_count > 64:
            print("NATIVE_MULTIPAGE_CATALOGUE_AND_ARTWORK_CONTINUATION=PASS", flush=True)

        for index, (account, _) in enumerate(accounts):
            for foreign in collected[1 - index]:
                code, data = request("GET", "/Users/" + account["User"]["Id"] + "/Items/" + foreign["Id"], token=account["AccessToken"])
                check(code in (401, 403, 404), "Foreign direct native entity exposed: " + foreign["Type"])
        print("NATIVE_REAL_VIEWS_TWO_OWNERS_DIRECT_IDS=PASS", flush=True)
        if MEDIA_MODE:
            repetitions = int(os.environ.get("VIVOAPK_NATIVE_STOP_REPETITIONS", "1"))
            check(1 <= repetitions <= 6, "Invalid bounded native Stop repetitions")
            for repetition in range(repetitions):
                if repetition:
                    private_backend.begin_independent_case("native-stop-repeat-" + str(repetition))
                exercise_native_media(base, accounts, collected, private_backend, catalogue_mock=mock)
                print("NATIVE_TWO_OWNER_STOP_REPETITION=" + str(repetition + 1) + ":PASS", flush=True)
            original_owner = accounts[0][0]["User"]["Id"]
            for client in ("Jellyfin Android TV", "Jellyfin iOS", "Jellyfin Windows", "Jellyfin Tizen", "Jellyfin webOS"):
                private_backend.begin_independent_case("native-family-" + client)
                code, account = request("POST", "/Users/AuthenticateByName", {
                    "Username": "synthetic-mega-user", "Pw": "synthetic-mega-password"}, client_name=client)
                check(code == 200 and account["User"]["Id"] == original_owner, "Native platform login changed owner")
                exercise_native_media(base, [(account, "Azul"), accounts[1]], collected, private_backend, owner_only=0, catalogue_mock=mock)
                print("NATIVE_MEDIA_DEVICE_FAMILY=" + client + ":PASS", flush=True)
            print("NATIVE_SIX_CLIENT_FAMILIES_AUTHORITATIVE_ORIGINS=PASS", flush=True)
            if PROGRESSIVE:
                from native_progressive_smoke import recovery
                recovery(base, accounts, collected, private_backend)
        if os.environ.get("VIVOAPK_NATIVE_DURABILITY") == "1":
            def restart(stopped_action=None):
                nonlocal process
                args = process.args
                process.terminate()
                process.wait(timeout=20)
                (fixture.DATAROOT / "run/jellyfin.sock").unlink(missing_ok=True)
                if stopped_action is not None:
                    stopped_action()
                process = subprocess.Popen(args, env=env, stdout=log, stderr=log)
                for _ in range(70):
                    check(process.poll() is None, "Disposable Jellyfin exited on restart")
                    try:
                        # SetupServer briefly serves Public before replacing
                        # its socket with the full authenticated application.
                        if request("GET", "/Users/Me", token=admin["AccessToken"])[0] == 200:
                            return
                    except (OSError, ValueError):
                        pass
                    time.sleep(1)
                raise RuntimeError("Restart readiness timed out")
            def snapshot_roundtrip(mutate):
                import importlib.util
                spec = importlib.util.spec_from_file_location("native_metadata_snapshot", Path("infra/native_metadata_snapshot.py"))
                module = importlib.util.module_from_spec(spec)
                spec.loader.exec_module(module)
                state = base.parent / "native-metadata-rollback"
                state.mkdir(mode=0o700)
                snapshot = module.NativeMetadataSnapshot(base, state, lambda: process.poll() is not None)
                saved = {}
                restart(lambda: saved.update(snapshot.capture(os.environ["GITHUB_SHA"])))
                mutate()
                restart(lambda: snapshot.restore(saved["snapshot"], saved["manifest_sha256"]))
            exercise_native_durability(accounts, collected, admin, query, restart, snapshot_roundtrip)
        if os.environ.get("VIVOAPK_NATIVE_BROWSER") == "1":
            account = accounts[0][0]
            views = query(account, "/Users/" + account["User"]["Id"] + "/Views")
            capture_native_client(base, account, views)
        if os.environ.get("VIVOAPK_NATIVE_DURABILITY") == "1":
            exercise_native_revocation(accounts, collected, admin, mock)
            exercise_native_catalog_refresh(accounts, collected, query, mock)
        for path in fixture.DATAROOT.rglob("*"):
            if path.is_file():
                check(b"synthetic-mega-password" not in path.read_bytes(), "Provider credential persisted")
        print("NATIVE_CREDENTIAL_STORAGE=PASS", flush=True)
    finally:
        process.terminate()
        try:
            process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)
        mock.shutdown()
        mock.server_close()
        fixture.MOCK.unlink(missing_ok=True)
        monitor.unlink(missing_ok=True)
        if private_backend is not None:
            private_backend.close()
        log.close()


if __name__ == "__main__":
    main()
