#!/bin/bash
set -euo pipefail
app="$RUNNER_TEMP/Probe.app"
bundle=local.vivoapk.ApplePlaybackProbe
mkdir -p "$app"
cp "$RUNNER_TEMP"/signals/{movie,episode}{0,1}.mp4 "$app/"
xcrun --sdk iphonesimulator clang -isysroot "$(xcrun --sdk iphonesimulator --show-sdk-path)" \
  -target "$(uname -m)-apple-ios16.0-simulator" -fobjc-arc -framework Foundation -framework UIKit \
  -framework CoreMedia -framework CoreVideo -framework MediaToolbox -framework AVFoundation \
  .github/tests/playback/ios/Video.m -o "$app/Probe"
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
python3 -u .github/tests/playback/live.py "$RUNNER_TEMP/signals" > "$RUNNER_TEMP/http.log" 2>&1 &
server=$!
trap 'kill "$server" || true; xcrun simctl shutdown "$phone" || true' EXIT
xcrun simctl bootstatus "$phone" -b > "$RUNNER_TEMP/boot.log"
xcrun simctl install "$phone" "$app"
xcrun simctl launch "$phone" "$bundle"
result="$(xcrun simctl get_app_container "$phone" "$bundle" data)/Documents/status.txt"
for i in {1..160}; do
  if test -f "$result" && grep -qE 'FAIL|IPHONE_AV_PASS' "$result"; then break; fi
  sleep 1
done
tail -24 "$RUNNER_TEMP/http.log"
cat "$result"
grep -q '^IPHONE_AV_PASS' "$result"
test "$(grep -c '^STOP sample=' "$result")" -eq 5
grep -qE '^LIVE_SEQUENCE [1-9]' "$RUNNER_TEMP/http.log"
xcrun simctl uninstall "$phone" "$bundle"
