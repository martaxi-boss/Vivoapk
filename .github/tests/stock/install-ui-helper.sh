#!/usr/bin/env bash
# Build an independent, self-targeting test instrument with official platform SDK
# tools only, in the disposable runner. It cannot replace or modify the Jellyfin APK.
set -euo pipefail
java_src="$(cd "$(dirname "$0")" && pwd)/ScreenAction.java"
work="$RUNNER_TEMP/fixture-ui-instrument"
mkdir -p "$work/classes" "$work/dex";cd "$work"
android="$ANDROID_HOME/platforms/android-35/android.jar"
test -f "$android"
bt="$(find "$ANDROID_HOME/build-tools" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -1)"
for cmd in d8 aapt2 zipalign apksigner;do test -x "$bt/$cmd";done
cat > AndroidManifest.xml <<'XML'
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="org.example.vivoapkscreenproof">
  <uses-sdk android:minSdkVersion="26" android:targetSdkVersion="35"/>
  <application android:hasCode="true" android:label="Disposable UI proof"/>
  <instrumentation android:name="org.example.vivoapkscreenproof.ScreenAction" android:targetPackage="org.example.vivoapkscreenproof" android:label="Post-login UI proof"/>
</manifest>
XML
javac --release 8 -classpath "$android" -d classes "$java_src"
jar cf tool.jar -C classes .
"$bt/d8" --min-api 26 --lib "$android" --output dex tool.jar
"$bt/aapt2" link -I "$android" --manifest AndroidManifest.xml -o plain.apk
(cd dex && zip -q -0 ../plain.apk classes.dex)
"$bt/zipalign" -f 4 plain.apk aligned.apk
# Standard disposable test-package signature; no release or application key.
ksp=$(openssl rand -hex 24);export SAFE_UI_FIXTURE_KS_PASS="$ksp";unset ksp
keytool -genkeypair -keystore disposable.p12 -storetype PKCS12 -storepass:env SAFE_UI_FIXTURE_KS_PASS -keyalg RSA -keysize 2048 -validity 1 -alias test -dname 'CN=Disposable synthetic UI test' >/dev/null 2>&1
"$bt/apksigner" sign --ks disposable.p12 --ks-pass env:SAFE_UI_FIXTURE_KS_PASS --out proof.apk aligned.apk
unset SAFE_UI_FIXTURE_KS_PASS
adb -s "$ANDROID_SERIAL" install -t proof.apk >/dev/null
adb -s "$ANDROID_SERIAL" shell pm list instrumentation | grep -F 'org.example.vivoapkscreenproof/.ScreenAction' >/dev/null || adb -s "$ANDROID_SERIAL" shell pm list instrumentation | grep -F 'org.example.vivoapkscreenproof/org.example.vivoapkscreenproof.ScreenAction' >/dev/null
echo 'SEPARATE_SELF_TARGETED_UI_TEST_INSTALLED; OFFICIAL_APK_UNCHANGED'
