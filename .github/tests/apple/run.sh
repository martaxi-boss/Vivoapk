#!/bin/bash
set -euo pipefail
app="$RUNNER_TEMP/Probe.app"
bundle=local.vivoapk.ApplePlaybackProbe
mkdir -p "$app"
case "${1:?expected matrix or dual}" in
  matrix) masters=6; cases=6; mode=-DMATRIX ;;
  dual) masters=2; cases=4; mode=-DDUAL_PT ;;
  *) exit 2 ;;
esac
test "$(find "$RUNNER_TEMP/media" -name master.m3u8 | wc -l)" -eq "$masters"
xcrun --sdk iphonesimulator clang "$mode" -isysroot "$(xcrun --sdk iphonesimulator --show-sdk-path)" \
  -target "$(uname -m)-apple-ios16.0-simulator" -fobjc-arc -framework Foundation -framework UIKit -framework CoreMedia -framework AVFoundation \
  .github/tests/apple/Playback.m -o "$app/Probe"
python3 - "$app/Info.plist" "$bundle" <<'PY'
import plistlib,sys
with open(sys.argv[1],"wb") as file:
    plistlib.dump(dict(CFBundleExecutable="Probe",CFBundleIdentifier=sys.argv[2],CFBundleName="Probe",
        CFBundlePackageType="APPL",CFBundleVersion="1",CFBundleShortVersionString="1.0",UIDeviceFamily=[1],
        CFBundleSupportedPlatforms=["iPhoneSimulator"],MinimumOSVersion="16.0",UILaunchScreen={},
        NSAppTransportSecurity=dict(NSAllowsLocalNetworking=True)),file)
PY
codesign --force --sign - "$app"
phone=$(xcrun simctl list devices available -j | python3 -c '
import sys, json
devices = json.load(sys.stdin)["devices"]
for runtime in reversed(sorted(devices)):
    if "SimRuntime.iOS-" in runtime:
        candidates=[d for d in devices[runtime] if d["name"].startswith("iPhone")]
        if candidates:
            print(candidates[0]["udid"])
            break')
test -n "$phone"
python3 -u - "$RUNNER_TEMP/media" >"$RUNNER_TEMP/http.log" 2>&1 <<'PY' &
import functools,sys,http.server
class Media(http.server.SimpleHTTPRequestHandler):
    extensions_map = {".vtt":"text/vtt", ".m3u8":"application/vnd.apple.mpegurl", ".ts":"video/mp2t", ".m4s":"video/iso.segment", ".mp4":"video/mp4"}
http.server.ThreadingHTTPServer(("127.0.0.1",28768),functools.partial(Media,directory=sys.argv[1])).serve_forever()
PY
server=$!
trap 'kill "$server" || true; xcrun simctl shutdown "$phone" || true' EXIT
xcrun simctl bootstatus "$phone" -b > "$RUNNER_TEMP/boot.log"
xcrun simctl install "$phone" "$app"
xcrun simctl launch "$phone" "$bundle"
result="$(xcrun simctl get_app_container "$phone" "$bundle" data)/Documents/status.txt"
for i in {1..160}; do
  if test -f "$result" && grep -qE 'FAIL|IOS_AVPLAYER_ALL_PASS' "$result"; then break; fi
  sleep 1
done
tail -24 "$RUNNER_TEMP/http.log"
cat "$result"
grep -q '^IOS_AVPLAYER_ALL_PASS' "$result"
test "$(grep -c '^IOS_AVPLAYER_CUE ' "$result")" -eq "$cases"
