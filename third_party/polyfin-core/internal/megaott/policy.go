package megaott

import "github.com/moodiness/polyfin/internal/accounts"

// Policy uses the original Polyfin settings. Applying it must take place
// through accounts.Store.UpdateSettings before the source and playback
// services start; no second cache, refresh scheduler or relay is created.
func Policy(s accounts.Settings) accounts.Settings {
 s.ServerName = "VivoAPK"
 s.SourceCachePreset = accounts.SourceCacheOff
 s.CacheSizeGB = 2
 s.SourceCacheDays = 0
 s.SourceCacheCreditDays = 0
 s.PreloadNextEpisodes = false
 s.PreloadWholeFiles = false
 s.LiveTvBufferMinutes = 0
 s.LiveTvRefreshHours = 12
 s.SendToSource = accounts.SendToSourceNone
 s.PreferDirectPlay = true
 s.Recording = false
 s.UpdateCheck = false
 s.IncludePrereleases = false
 s.LocalDiscovery = false
 s.DLNA = false
 s.QuickConnectEnabled = false
 s.PersonalAddons = true
 s.ServerImports = false
 s.ShareLinks = false
 return s
}
