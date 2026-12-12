// Offline acceptance prototype only. Not served or imported by VivoAPK.
function createProbe(config) {
  "use strict";
  // Acceptance-only: the operator must confirm the real phone and native
  // lifecycle state. A Web route, DOM visibility or viewport is NOT proof.
  let initialConsumed = false;
  let requestAttempted = false;
  let releaseAttempted = false;

  function eligible(c) {
    try {
      if (!config || config.isolated !== true ||
          typeof config.approvedDevice !== "string" || !config.approvedDevice ||
          typeof config.approvedVersion !== "string" || !config.approvedVersion ||
          typeof config.scope !== "string" || !/^[A-Za-z0-9_-]{1,128}$/.test(config.scope) ||
          !c || c.confirmedAndroidPhone !== true || c.scope !== config.scope ||
          c.authenticated !== true || c.navigationConfirmed !== true ||
          c.nativePlayerInactiveConfirmed !== true || c.otherNativeActivityPossible !== false)
        return false;
      const shell = c.shell;
      const host = shell && shell.AppHost;
      return !!(c.nativeInterface && host &&
        typeof shell.enableFullscreen === "function" &&
        typeof shell.disableFullscreen === "function" &&
        host.appName() === "Jellyfin for Android" &&
        host.appVersion() === config.approvedVersion &&
        host.deviceId() === config.approvedDevice &&
        host.getDefaultLayout() === "mobile");
    } catch (_) {
      return false;
    }
  }

  function store(c, value) {
    try {
      const storage = c.storage;
      const key = "vivoapk.orientation.acceptance.v1." + config.scope;
      if (!storage || typeof storage.getItem !== "function" ||
          typeof storage.setItem !== "function") return null;
      let saved = storage.getItem(key);
      if (value !== undefined || saved === null) {
        saved = value === undefined ? "1" : value;
        storage.setItem(key, saved);
        if (storage.getItem(key) !== saved) return null;
      }
      return saved === "0" || saved === "1" ? saved : null;
    } catch (_) {
      return null;
    }
  }

  return Object.freeze({
    // No automatic re-entry, observer, player hooks, or timer is installed.
    enter(c) {
      if (!eligible(c) || c.initialEntryConfirmed !== true) return "blocked";
      if (initialConsumed) return "already-evaluated";
      initialConsumed = true;
      const pref = store(c);
      if (pref === null) return "storage-unavailable";
      if (pref === "0") return "disabled";
      if (c.orientation === "landscape") return "already-landscape";
      if (c.orientation !== "portrait") return "orientation-unknown";
      requestAttempted = true;
      try {
        c.shell.enableFullscreen();
        // NativeShell supplies no acknowledgement of the physical rotation.
        return "requested-unconfirmed";
      } catch (_) {
        return "request-failed-no-retry";
      }
    },
    observe(c) {
      if (!eligible(c)) return "blocked";
      if (!requestAttempted) return "no-request";
      return c.orientation === "landscape" ?
        "landscape-observed-not-ownership-proof" : "rotation-unconfirmed";
    },
    setPreference(enabled, c) {
      if (typeof enabled !== "boolean" || !eligible(c) ||
          c.userActionConfirmed !== true) return "blocked";
      if (store(c, enabled ? "1" : "0") === null) return "storage-unavailable";
      // Only a separately confirmed, probe-owned navigation fullscreen may
      // be released. Merely seeing landscape does not establish ownership.
      if (!enabled && requestAttempted && !releaseAttempted &&
          c.probeOwnedNavigationFullscreenConfirmed === true) {
        releaseAttempted = true;
        try {
          c.shell.disableFullscreen();
          return "disabled-release-requested-unconfirmed";
        } catch (_) {
          return "disabled-release-failed-no-retry";
        }
      }
      return enabled ? "enabled-for-next-safe-entry" : "disabled";
    }
  });
}

module.exports = createProbe;
