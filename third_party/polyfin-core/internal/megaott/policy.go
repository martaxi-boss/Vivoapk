package megaott

import (
 "net/netip"
 "github.com/moodiness/polyfin/internal/accounts"
)

// Policy uses the original Polyfin settings. Applying it must take place
// through accounts.Store.UpdateSettings before the source and playback
// services start; no second cache, refresh scheduler or relay is created.
func Policy(s accounts.Settings) accounts.Settings {
 s.ServerName = "VivoAPK"
 s.PublicAddress = "https://serveriptv.duckdns.org"
 s.LocalAddress = s.PublicAddress
 s.WebTheme = accounts.WebThemeNone
 s.CustomCss = ""
 s.CustomJs = ""
 s.HTTPSMode = "off"
 s.HTTPSRedirect = false
 s.SiloApps = false
 s.Metrics = false
 s.TorrentStreams = false
 s.ProviderIssuer = ""
 s.ProviderClientID = ""
 s.ProviderClientSecret = ""
 s.ProviderCreateAccounts = false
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
 s.Backups = false
 s.Trickplay = false
 s.ChapterImages = false
 s.ConvertedDownloads = false
 s.RemuxDB = false
 s.KnownProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32"),netip.MustParsePrefix("::1/128")}
 s.KnownProxyNames = nil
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
