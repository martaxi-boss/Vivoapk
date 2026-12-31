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
  -target "$(uname -m)-apple-ios16.0-simulator" -fobjc-arc -framework Foundation -framework UIKit -framework CoreMedia -framework AVFoundation -framework WebKit \
  .github/tests/apple/Playback.m -o "$app/Probe"
python3 - "$app/Info.plist" "$bundle" <<'PY'
import plistlib,sys
with open(sys.argv[1],"wb") as file:
    plistlib.dump(dict(CFBundleExecutable="Probe",CFBundleIdentifier=sys.argv[2],CFBundleName="Probe",
        CFBundlePackageType="APPL",CFBundleVersion="1",CFBundleShortVersionString="1.0",UIDeviceFamily=[1,2],
        CFBundleSupportedPlatforms=["iPhoneSimulator"],MinimumOSVersion="16.0",UILaunchScreen={},
        NSAppTransportSecurity=dict(NSAllowsLocalNetworking=True)),file)
PY
# Read the exact reviewed source, as in the Android job, before signing.
python3 - "$app/landscape.html" <<'PY'
import json,pathlib,re,subprocess,sys
p=pathlib.Path
manifest=p('docs/PENDING_RELEASE.json')
if not manifest.exists():manifest=p('docs/CANDIDATO.json')
m=json.loads(manifest.read_text())
source=m['source_commit']
assert re.fullmatch('[a-f0-9]{40}',source)
subprocess.run(['git','merge-base','--is-ancestor',source,'HEAD'],check=True)
tree=subprocess.check_output(['git','rev-parse',source+':third_party/polyfin-core'],text=True).strip()
assert tree==m['native_tree']
script=subprocess.check_output(['git','show',source+':third_party/polyfin-core/internal/server/vivoapk-channels-web.js'],text=True)
template=p('.github/tests/web/landscape.html').read_text()
assert template.count('/*SERVER_EXTENSION*/')==1 and '</script' not in script.lower()
p(sys.argv[1]).write_text(template.replace('/*SERVER_EXTENSION*/',script))
PY
codesign --force --sign - "$app"
choose_simulator() {
  xcrun simctl list devices available -j | python3 -c '
import sys, json
devices = json.load(sys.stdin)["devices"]
for runtime in reversed(sorted(devices)):
    if "SimRuntime.iOS-" in runtime:
        candidates=[d for d in devices[runtime] if d["name"].startswith(sys.argv[1]) and d["state"]=="Shutdown"]
        if candidates:
            print(candidates[0]["udid"])
            break' "$1"
}
phone=$(choose_simulator iPhone)
tablet=$(choose_simulator iPad)
test -n "$phone" && test -n "$tablet"
python3 -u - "$RUNNER_TEMP/media" >"$RUNNER_TEMP/http.log" 2>&1 <<'PY' &
import functools,sys,http.server
class Media(http.server.SimpleHTTPRequestHandler):
    extensions_map = {".vtt":"text/vtt", ".m3u8":"application/vnd.apple.mpegurl", ".ts":"video/mp2t", ".m4s":"video/iso.segment", ".mp4":"video/mp4"}
http.server.ThreadingHTTPServer(("127.0.0.1",28768),functools.partial(Media,directory=sys.argv[1])).serve_forever()
PY
server=$!
active="$phone"
trap 'kill "$server" || true; xcrun simctl shutdown "$active" || true' EXIT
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
grep -q '^IOS_LANDSCAPE_WEBKIT=PASS windows=5' "$result"
grep -q '^IOS_AVPLAYER_ALL_PASS' "$result"
test "$(grep -c '^IOS_AVPLAYER_CUE ' "$result")" -eq "$cases"

# Run the same signed WebKit fixture in the iPad simulator, outside iPhone
# compatibility mode. This is a layout probe, not a second AVPlayer result.
xcrun simctl shutdown "$phone"
active="$tablet"
xcrun simctl bootstatus "$tablet" -b > "$RUNNER_TEMP/tablet-boot.log"
xcrun simctl install "$tablet" "$app"
xcrun simctl launch "$tablet" "$bundle"
result="$(xcrun simctl get_app_container "$tablet" "$bundle" data)/Documents/status.txt"
for i in {1..50}; do
  if test -f "$result" && grep -qE 'FAIL|IPAD_LANDSCAPE_WEBKIT=PASS' "$result"; then break; fi
  sleep 1
done
cat "$result"
grep -q '^IPAD_LANDSCAPE_WEBKIT=PASS windows=5' "$result"
