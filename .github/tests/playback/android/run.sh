#!/bin/bash
set -euo pipefail
here="$GITHUB_WORKSPACE/.github/tests/playback"
export PATH="$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
export JAVA_HOME="$JAVA_HOME_17_X64"
sudo setfacl -m "u:$(id -un):rw" /dev/kvm
if ! command -v ffmpeg; then sudo apt-get -qq update; sudo apt-get -qq install -y ffmpeg; fi
cd "$RUNNER_TEMP"
sdkmanager --list > sdk.list
case "$1" in
  tv)
    target=tv_720p
    television=true
    img=$(python3 - <<'PY'
import re
all_images = re.findall(r'system-images;android-(\d+);(android-tv|google-tv);x86_64\b',open('sdk.list').read())
for api in (34,35,33,36,32,31,30):
    for flavor in ('android-tv','google-tv'):
        if (str(api),flavor) in all_images:
            print(f'system-images;android-{api};{flavor};x86_64')
            exit(0)
raise SystemExit('No supported TV image advertised')
PY
)
    ;;
  mobile) img='system-images;android-35;google_apis;x86_64'; target=pixel_2; television=false ;;
  *) exit 2 ;;
esac
echo "EMULATOR_IMAGE=$img HARDWARE=$target"
sdkmanager "$img" > sdk.log || { tail -25 sdk.log; exit 1; }
export ANDROID_USER_HOME="$RUNNER_TEMP/user" ANDROID_EMULATOR_HOME="$RUNNER_TEMP/user" ANDROID_AVD_HOME="$RUNNER_TEMP/user/avd"
mkdir -p "$ANDROID_AVD_HOME"
echo no | avdmanager create avd --force --name vivo --package "$img" --device "$target" --path "$ANDROID_AVD_HOME/vivo.avd"
test -s "$ANDROID_AVD_HOME/vivo.avd/config.ini"
if ! test -s "$ANDROID_AVD_HOME/vivo.ini"; then
  printf 'avd.ini.encoding=UTF-8\npath=%s\ntarget=%s\n' "$ANDROID_AVD_HOME/vivo.avd" "$(cut -d';' -f2 <<<"$img")" > "$ANDROID_AVD_HOME/vivo.ini"
fi
emulator -list-avds | grep -Fx vivo
python3 "$here/signals.py" "$RUNNER_TEMP/media"
cp -R "$here/../tx3g" probe
cp "$here/android/Proof.java" probe/src/main/java/org/vivoapk/verification/Proof.java
mkdir -p probe/src/main/assets
cp media/movie.mkv media/episode.mp4 probe/src/main/assets/
sed -i "/^dependencies {/a\\    implementation 'androidx.media3:media3-exoplayer-hls:1.8.0'" probe/build.gradle
sed -i -e '/<application /i\  <uses-permission android:name="android.permission.INTERNET"/>' -e 's/<application /<application android:usesCleartextTraffic="true" /' probe/src/main/AndroidManifest.xml
curl -fLsS --retry 2 -o gradle.zip https://services.gradle.org/distributions/gradle-8.14.3-bin.zip
digest=$(curl -fLsS --retry 2 https://services.gradle.org/distributions/gradle-8.14.3-bin.zip.sha256)
echo "$digest  gradle.zip" | sha256sum -c -
unzip -q gradle.zip
./gradle-8.14.3/bin/gradle -p probe --no-daemon assembleDebug
python3 -u "$here/live.py" media > live.log 2>&1 &
web=$!
trap 'adb reverse --remove tcp:28980 || true; adb emu kill || true; kill "$web" || true' EXIT
adb start-server
emulator -avd vivo -accel on -no-window -no-audio -no-snapshot -no-boot-anim -gpu swiftshader -memory 2048 -cores 2 -camera-front none -camera-back none >emu.log 2>&1 &
pid=$!
sleep 8
kill -0 "$pid" || { tail -30 emu.log; exit 1; }
timeout 300 bash -c 'adb wait-for-device; until adb shell getprop sys.boot_completed | grep -q 1; do sleep 2; done' || { tail -30 emu.log; exit 1; }
adb shell input keyevent KEYCODE_WAKEUP
adb shell wm dismiss-keyguard
adb reverse tcp:28980 tcp:28980
adb install -t "$(find probe/build/outputs/apk/debug -name '*.apk' -print -quit)"
adb logcat -c
adb shell am start -W -n org.vivoapk.verification/.Proof --ez television "$television"
for i in {1..150}; do
  result=$(adb logcat -d -s VivoProof:I AndroidRuntime:E)
  if grep -qE 'PLAYBACK_ANDROID_PASS|FAIL|FATAL EXCEPTION' <<< "$result"; then break; fi
  sleep 1
done
echo "$result"
tail -22 live.log
grep -q PLAYBACK_ANDROID_PASS <<< "$result"
grep -qE '^LIVE_SEQUENCE [1-9]' live.log
adb uninstall org.vivoapk.verification
