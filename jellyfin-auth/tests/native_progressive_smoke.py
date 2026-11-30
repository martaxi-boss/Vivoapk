"""Opt-in native DirectPlay API acceptance on generated, owned sources."""
import json
import uuid
import time
from urllib.parse import parse_qsl, urlencode, urlsplit


def _read(route, token=None, start=0, end=65535, method="GET"):
    import jellyfin_12_4_smoke as fixture
    connection = fixture.Connection(fixture.DATAROOT / "run/jellyfin.sock")
    headers = {"Range": f"bytes={start}-{end}"}
    if token:
        headers["X-Emby-Token"] = token
        headers["Authorization"] = ('MediaBrowser Client="' + fixture._SESSION_TEST_CLIENTS.get(token, "VivoAPK-CI")
            + '", Device="CI", DeviceId="' + fixture._SESSION_TEST_DEVICES.get(token, "vivoapk-ci-invalid")
            + '", Version="1.0.0", Token="' + token + '"')
    try:
        connection.request(method, route, headers=headers)
        response = connection.getresponse()
        return response.status, response.read(2 * 1024 * 1024), dict(response.getheaders())
    finally:
        connection.close()


def _negotiate(account, item):
    import jellyfin_12_4_smoke as fixture
    from native_presentation_smoke import check
    token = account["AccessToken"]
    code, info = fixture.request("POST", "/Items/" + item["Id"] + "/PlaybackInfo", {
        "UserId": account["User"]["Id"], "IsPlayback": True, "AutoOpenLiveStream": True,
        "MaxStreamingBitrate": 80000000, "DeviceProfile": {
            "Name": "Native generated DirectPlay", "MaxStreamingBitrate": 80000000,
            "DirectPlayProfiles": [{"Container": "mp4", "Type": "Video", "VideoCodec": "h264", "AudioCodec": "aac"}],
            "TranscodingProfiles": [{"Container": "ts", "Type": "Video", "VideoCodec": "h264",
                "AudioCodec": "aac", "Protocol": "hls", "Context": "Streaming"}]}}, token=token, accept_encoding="gzip, deflate, br")
    check(code == 200 and len(info.get("MediaSources", [])) == 1, "Progressive negotiation failed")
    source = info["MediaSources"][0]
    check(source.get("SupportsDirectPlay") and not source.get("SupportsTranscoding")
          and not source.get("SupportsDirectStream") and source.get("IsRemote") is False,
          "Native profile did not approve sole DirectPlay")
    path = urlsplit(source.get("Path", ""))
    check(path.hostname == "localhost" and path.path.lower() == "/videos/" + item["Id"].lower() + "/stream",
          "Progressive path is not owned by disposable Jellyfin")
    pairs = [(k,v) for k,v in parse_qsl(path.query) if k.lower() != "apikey"]
    route = path.path + "?" + urlencode(pairs)
    return info, source, route


def exercise(base, accounts, collected, backend, owner_only=None):
    import jellyfin_12_4_smoke as fixture
    from native_presentation_smoke import check

    read = _read

    for index, (account, _) in enumerate(accounts):
        if owner_only is not None and index != owner_only:
            continue
        token = account["AccessToken"]
        other = accounts[1-index][0]["AccessToken"]
        kind = "Movie" if index == 0 else "Episode"
        item = next(row for row in collected[index] if row["Type"] == kind)
        episode = next(row for row in collected[index] if row["Type"] == "Episode")
        series = next(row for row in collected[index] if row["Type"] == "Series")
        season = next(row for row in collected[index] if row["Type"] == "Season")
        queue_route = "/Shows/" + series["Id"] + "/Episodes?" + urlencode({
            "UserId": account["User"]["Id"], "SeasonId": season["Id"],
            "IsVirtualUnaired": "false", "IsMissing": "false", "Fields": "Chapters,MediaSources,Trickplay"})
        queue_code, queue = fixture.request("GET", queue_route, token=token)
        check(queue_code == 200 and any(row["Id"] == episode["Id"] for row in (queue or {}).get("Items", [])),
              "Official native episode play queue omitted authorized episode HTTP " + str(queue_code))
        initial_calls = len(backend.file_upstream.calls)
        info, source, route = _negotiate(account, item)
        path = urlsplit(route)
        pairs = parse_qsl(path.query)
        for identity in (None, other, "synthetic-invalid-token"):
            check(read(route, identity)[0] in (401,403,404), "Progressive foreign/anonymous read accepted")
        for key, value in (("DeviceId", "wrong-device"), ("PlaySessionId", uuid.uuid4().hex),
                           ("MediaSourceId", uuid.uuid4().hex), ("Static", "false"),
                           ("LiveStreamId", "unexpected"), ("Params", "unexpected")):
            forged = [(k,v) for k,v in pairs if k.lower() != key.lower()] + [(key,value)]
            check(read(path.path + "?" + urlencode(forged), token)[0] in (401,403,404),
                  "Progressive substituted selector accepted: " + key)
        check(read(route + "&Static=true", token)[0] in (401,403,404), "Progressive duplicate accepted")
        check(read(route, token, method="POST")[0] in (401,403,404,405), "Progressive POST accepted")
        report = {"ItemId": item["Id"], "MediaSourceId": source["Id"], "PlaySessionId": info["PlaySessionId"],
                  "PositionTicks": 0, "CanSeek": True, "PlayMethod": "DirectPlay",
                  "NowPlayingQueue": [{"Id": item["Id"], "PlaylistItemId": "owned-playlist-entry"}]}
        foreign_item = next(row for row in collected[1-index] if row["Type"] == "Episode")
        for forged_queue in ([{"Id": foreign_item["Id"]}], [{"Id": item["Id"], "Path": "https://untrusted.invalid/source"}]):
            forged_report = dict(report, NowPlayingQueue=forged_queue)
            check(fixture.request("POST", "/Sessions/Playing", forged_report, token=token)[0] in (401,403,404),
                  "Foreign or embedded native queue accepted")
        check(fixture.request("POST", "/Sessions/Playing", report, token=token)[0] in (200,204),
              "Progressive start report refused")
        expected = (base / ("private-native-a.mp4" if index == 0 else "private-native-b.mp4")).read_bytes()
        for start, end in ((0,65535), (65536,131071), (len(expected)-4096,len(expected)-1)):
            code, body, headers = read(route, token, start, end)
            check(code == 206 and body == expected[start:end+1], "Original native Range bytes changed")
            check(any(k.lower() == "content-range" and v == f"bytes {start}-{end}/{len(expected)}"
                      for k,v in headers.items()), "Native Content-Range changed")
        observed = backend.file_upstream.calls[initial_calls:]
        client = fixture._SESSION_TEST_CLIENTS[token].lower()
        expected_host = "tv.media.example.com" if any(x in client for x in ("tizen", "webos")) else "media.example.com"
        check(observed and all(urlsplit(call[0]).hostname == expected_host for call in observed),
              "Progressive selected wrong authoritative DNS family")
        report["PositionTicks"] = 10000000
        check(fixture.request("POST", "/Sessions/Playing/Stopped", report, token=other)[0] in (401,403,404),
              "Foreign Stop accepted")
        check(read(route, token)[0] == 206, "Foreign Stop interrupted owner")
        check(fixture.request("POST", "/Sessions/Playing/Stopped", report, token=token)[0] in (200,204),
              "Progressive owner Stop refused")
        check(read(route, token)[0] in (401,403,404), "Progressive replay after Stop accepted")
        check(backend.count() == 0 and not fixture.transcode_cache_files(base), "Progressive Stop leaked lease/cache")
        print("NATIVE_PROGRESSIVE_RANGE_SELECTORS_TWO_OWNERS_STOP_REPLAY=" + json.dumps({"kind":kind,"passed":True}), flush=True)


def recovery(base, accounts, collected, backend):
    """Real revocation and both 80s watchdog paths, without shortened timers."""
    import jellyfin_12_4_smoke as fixture
    from native_presentation_smoke import check
    account = accounts[0][0]
    token = account["AccessToken"]
    item = next(row for row in collected[0] if row["Type"] == "Movie")
    for case in ("revoked", "unused", "abandoned"):
        backend.begin_independent_case("native-progressive-" + case)
        marker = "VIVOAPK_PRIVATE_NATIVE_RECOVERY_LEASE=PASS"
        log = base / "logs/launch.log"
        marker_before = log.read_text(errors="replace").count(marker)
        started = time.monotonic()
        info, source, route = _negotiate(account, item)
        check(backend.count() == 1, "Progressive recovery case did not reserve lease")
        report = {"ItemId": item["Id"], "MediaSourceId": source["Id"],
                  "PlaySessionId": info["PlaySessionId"], "PositionTicks": 0,
                  "CanSeek": True, "PlayMethod": "DirectPlay"}
        if case != "unused":
            check(fixture.request("POST", "/Sessions/Playing", report, token=token)[0] in (200,204),
                  "Progressive recovery start refused")
            check(_read(route, token)[0] == 206, "Progressive recovery initial Range refused")
        if case == "revoked":
            backend.statuses["synthetic-mega-user"] = "DISABLED"
            try:
                code, body, _ = _read(route, token)
                check(code in (401,403,404),
                      "Revoked progressive source still returned media")
            finally:
                backend.statuses["synthetic-mega-user"] = "ACTIVE"
            check(fixture.request("POST", "/Sessions/Playing/Stopped", report, token=token)[0] in (200,204),
                  "Revoked progressive lease could not be retired")
        else:
            deadline = time.monotonic() + 105
            while time.monotonic() < deadline:
                if backend.count() == 0 and log.read_text(errors="replace").count(marker) > marker_before:
                    break
                time.sleep(.25)
            else:
                raise RuntimeError("Native progressive watchdog did not retire its exact binding")
            check(_read(route, token)[0] in (401,403,404), "Retired watchdog URL replay accepted")
        check(backend.count() == 0 and not fixture.transcode_cache_files(base),
              "Progressive recovery left lease or cache: " + case)
        check(fixture.request("GET", "/Users/Me", token=accounts[1][0]["AccessToken"])[0] == 200,
              "Progressive recovery affected other owner")
        print("NATIVE_PROGRESSIVE_RECOVERY=" + json.dumps({"case":case,"passed":True,"elapsed_seconds":round(time.monotonic()-started,3)}), flush=True)
