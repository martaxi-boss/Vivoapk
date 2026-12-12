// Reproduce with node probe.test.cjs. No network, APK, VPS or real client.
const createProbe = require('./probe.cjs');
function runSuite(createProbe) {
  "use strict";
  const results = [];
  function eq(actual, expected) {
    if (actual !== expected) throw new Error("expected " + JSON.stringify(expected) + ", got " + JSON.stringify(actual));
  }
  function test(name, fn) {
    try { fn(); results.push({name,pass:true}); }
    catch (e) { results.push({name,pass:false,error:String(e)}); }
  }
  function fixture(configChanges = {}, contextChanges = {}) {
    const calls = [];
    const map = new Map();
    const config = Object.assign({isolated:true,approvedDevice:"fixture-phone",approvedVersion:"2.7.3",scope:"fixture-scope"}, configChanges);
    const storage = {
      getItem: key => map.has(key) ? map.get(key) : null,
      setItem: (key, value) => map.set(key, value)
    };
    const shell = {
      AppHost: {
        appName: () => "Jellyfin for Android",
        appVersion: () => "2.7.3",
        deviceId: () => "fixture-phone",
        getDefaultLayout: () => "mobile"
      },
      enableFullscreen: () => calls.push("enable"),
      disableFullscreen: () => calls.push("disable")
    };
    const c = Object.assign({
      confirmedAndroidPhone:true, scope:"fixture-scope", authenticated:true,
      navigationConfirmed:true, nativePlayerInactiveConfirmed:true,
      otherNativeActivityPossible:false, initialEntryConfirmed:true,
      nativeInterface:{}, shell, storage, orientation:"portrait",
      userActionConfirmed:true, probeOwnedNavigationFullscreenConfirmed:false
    }, contextChanges);
    return {config,c,probe:createProbe(config),calls,map,key:"vivoapk.orientation.acceptance.v1.fixture-scope"};
  }
  test("initial authenticated portrait requests original bridge once", () => {
    const f=fixture(); eq(f.probe.enter(f.c),"requested-unconfirmed");
    eq(f.calls.join(","),"enable"); eq(f.map.get(f.key),"1");
    eq(f.probe.enter(f.c),"already-evaluated"); eq(f.calls.length,1);
  });
  test("already landscape never rotates later in same initial entry", () => {
    const f=fixture({}, {orientation:"landscape"}); eq(f.probe.enter(f.c),"already-landscape");
    f.c.orientation="portrait"; eq(f.probe.enter(f.c),"already-evaluated"); eq(f.calls.length,0);
  });
  test("unknown orientation does not guess or retry", () => {
    const f=fixture({}, {orientation:"unknown"}); eq(f.probe.enter(f.c),"orientation-unknown");
    f.c.orientation="portrait"; eq(f.probe.enter(f.c),"already-evaluated"); eq(f.calls.length,0);
  });
  for (const [name,config,context] of [
    ["stable service disabled",{isolated:false},{}],
    ["unapproved physical phone",{}, {confirmedAndroidPhone:false}],
    ["unverified native idle state",{}, {nativePlayerInactiveConfirmed:false}],
    ["native activity may be active",{}, {otherNativeActivityPossible:true}],
    ["unverified initial entry",{}, {initialEntryConfirmed:false}],
    ["navigation not confirmed",{}, {navigationConfirmed:false}],
    ["logged out",{}, {authenticated:false}],
    ["different scope",{}, {scope:"other"}],
    ["bridge absent",{}, {shell:null}],
    ["native interface absent",{}, {nativeInterface:null}],
    ["version not approved",{approvedVersion:"different"},{}],
    ["device not enrolled",{approvedDevice:"different"},{}],
    ["missing scope",{scope:""},{}]
  ]) test(name + " is untouched", () => {
    const f=fixture(config,context); eq(f.probe.enter(f.c),"blocked"); eq(f.calls.length,0); eq(f.map.size,0);
  });
  for (const [name, app, layout] of [
    ["Android TV","Jellyfin for Android TV","tv"],
    ["iOS","Jellyfin Mobile","mobile"],
    ["desktop","Jellyfin Web","desktop"],
    ["TV layout","Jellyfin for Android","tv"]
  ]) test(name + " is untouched", () => {
    const f=fixture(); f.c.shell.AppHost.appName=()=>app; f.c.shell.AppHost.getDefaultLayout=()=>layout;
    eq(f.probe.enter(f.c),"blocked"); eq(f.calls.length,0); eq(f.map.size,0);
  });
  test("preference false is preserved on reopen", () => {
    const f=fixture(); f.map.set(f.key,"0");
    eq(f.probe.enter(f.c),"disabled"); eq(f.calls.length,0); eq(f.map.get(f.key),"0");
    eq(createProbe(f.config).enter(f.c),"disabled"); eq(f.calls.length,0);
  });
  test("unavailable storage fails closed", () => {
    const f=fixture({}, {storage:null}); eq(f.probe.enter(f.c),"storage-unavailable"); eq(f.calls.length,0);
  });
  test("blocked storage writes fail closed on first use", () => {
    const f=fixture(); f.c.storage.setItem=()=>{throw new Error("denied")};
    eq(f.probe.enter(f.c),"storage-unavailable"); eq(f.calls.length,0);
  });
  test("malformed preference is not overwritten", () => {
    const f=fixture(); f.map.set(f.key,"other");
    eq(f.probe.enter(f.c),"storage-unavailable"); eq(f.map.get(f.key),"other"); eq(f.calls.length,0);
  });
  test("native request failure does not retry", () => {
    const f=fixture(); f.c.shell.enableFullscreen=()=>{f.calls.push("failed");throw new Error("native rejection")};
    eq(f.probe.enter(f.c),"request-failed-no-retry"); eq(f.probe.enter(f.c),"already-evaluated"); eq(f.calls.length,1);
  });
  test("physical observation is not fullscreen ownership proof", () => {
    const f=fixture(); f.probe.enter(f.c);
    eq(f.probe.observe(f.c),"rotation-unconfirmed"); f.c.orientation="landscape";
    eq(f.probe.observe(f.c),"landscape-observed-not-ownership-proof"); eq(f.calls.length,1);
  });
  test("cannot opt out through a hidden panel during playback", () => {
    const f=fixture(); f.probe.enter(f.c); f.c.nativePlayerInactiveConfirmed=false;
    f.c.probeOwnedNavigationFullscreenConfirmed=true;
    eq(f.probe.setPreference(false,f.c),"blocked"); eq(f.calls.join(","),"enable"); eq(f.map.get(f.key),"1");
  });
  test("opt out is persistent without unsafe fullscreen release", () => {
    const f=fixture(); f.probe.enter(f.c); f.c.orientation="landscape";
    eq(f.probe.setPreference(false,f.c),"disabled"); eq(f.calls.join(","),"enable");
    eq(createProbe(f.config).enter(f.c),"disabled"); eq(f.map.get(f.key),"0");
  });
  test("explicit confirmed probe ownership permits a single release", () => {
    const f=fixture(); f.probe.enter(f.c); f.c.probeOwnedNavigationFullscreenConfirmed=true;
    eq(f.probe.setPreference(false,f.c),"disabled-release-requested-unconfirmed");
    eq(f.probe.setPreference(false,f.c),"disabled"); eq(f.calls.join(","),"enable,disable");
  });
  test("release failure is never retried", () => {
    const f=fixture(); f.probe.enter(f.c); f.c.probeOwnedNavigationFullscreenConfirmed=true;
    f.c.shell.disableFullscreen=()=>{f.calls.push("release-failed");throw new Error("native rejection")};
    eq(f.probe.setPreference(false,f.c),"disabled-release-failed-no-retry"); eq(f.probe.setPreference(false,f.c),"disabled");
    eq(f.calls.join(","),"enable,release-failed"); eq(f.map.get(f.key),"0");
  });
  test("re-enable applies only on a fresh safe entry", () => {
    const f=fixture(); f.map.set(f.key,"0"); eq(f.probe.enter(f.c),"disabled");
    eq(f.probe.setPreference(true,f.c),"enabled-for-next-safe-entry"); eq(f.calls.length,0);
    eq(f.probe.enter(f.c),"already-evaluated"); eq(createProbe(f.config).enter(f.c),"requested-unconfirmed");
    eq(f.calls.join(","),"enable");
  });
  test("no user action means no preference change", () => {
    const f=fixture(); f.c.userActionConfirmed=false;
    eq(f.probe.setPreference(false,f.c),"blocked"); eq(f.map.size,0); eq(f.calls.length,0);
  });
  test("missing native functions never alters storage or screen", () => {
    const f=fixture(); delete f.c.shell.disableFullscreen;
    eq(f.probe.enter(f.c),"blocked"); eq(f.calls.length,0); eq(f.map.size,0);
  });
  test("bridge identity exception is contained", () => {
    const f=fixture(); f.c.shell.AppHost.deviceId=()=>{throw new Error("not ready")};
    eq(f.probe.enter(f.c),"blocked"); eq(f.calls.length,0); eq(f.map.size,0);
  });
  return results;
}
const results = runSuite(createProbe);
for (const result of results) console.log((result.pass ? 'PASS ' : 'FAIL ') + result.name + (result.error ? ': ' + result.error : ''));
console.log(results.filter(result => result.pass).length + '/' + results.length + ' checks passed (simulated native bridge)');
if (results.some(result => !result.pass)) process.exitCode = 1;
