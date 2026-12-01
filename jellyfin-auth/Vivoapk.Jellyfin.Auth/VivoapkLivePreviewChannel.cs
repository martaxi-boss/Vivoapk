using Microsoft.Extensions.DependencyInjection;
using System.Collections.Generic;
using System.Globalization;
using System.Linq;
using Jellyfin.Data.Enums;
using Jellyfin.Database.Implementations.Entities;
using MediaBrowser.Common.Extensions;
using MediaBrowser.Controller.Channels;
using MediaBrowser.Controller.Providers;
using MediaBrowser.Model.Channels;
using MediaBrowser.Model.Dto;
using MediaBrowser.Model.Entities;
using MediaBrowser.Model.MediaInfo;
using Microsoft.AspNetCore.Http;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>
/// Experimental isolated-channel preview. Each provider is assigned a distinct
/// Jellyfin ChannelId; one globally shared IChannel indexed multiple users into
/// the same channel and exposed foreign items in Jellyfin 12.4. No credential
/// content may be persisted to STRM/M3U files, databases, logs or GitHub.
/// Not a production-ready full catalog.
/// </summary>
public sealed class VivoapkLivePreviewChannel : IChannel, IRequiresMediaInfoCallback, IHasCacheKey
{
    public const int MaxChannels = 64; // 64 subscriber reservations, two source families each
    private readonly int _slot;
    private readonly bool _smartTv;
    internal int NativeSlot => _slot;
    internal bool NativeSmartTv => _smartTv;
    private readonly IHttpContextAccessor? _httpContextAccessor;
    private readonly MegaResolverClient _resolver = new();
    public VivoapkLivePreviewChannel(int slot, bool smartTv = false, IHttpContextAccessor? httpContextAccessor = null)
    {
        if (slot is < 0 or >= MaxChannels)
            throw new ArgumentOutOfRangeException(nameof(slot));
        _slot = slot;
        _smartTv = smartTv;
        _httpContextAccessor = httpContextAccessor;
    }
    public static bool IsSmartTv(string platform) => platform is "tizen" or "webos";
    public static string ChannelNameFor(int slot, bool smartTv = false)
        => $"VivoAPK — Conteúdos {slot + 1}" + (smartTv ? " — Smart TV" : "");
    private string MediaIdPrefix => "slot:" + _slot + ":" + (_smartTv ? "tv" : "general") + ":";
    private sealed record PilotStream(string ExternalId, string Title, string ProviderId);
    private sealed class PilotSnapshot(
        Guid owner, DateTime expires, string origin, string username,
        string password, List<PilotStream> streams,
        bool categoryNavigation, string platform,
        List<PilotStream> movieCategories, List<PilotStream> seriesCategories)
    {
        public Guid Owner { get; } = owner;
        public DateTime Expires { get; } = expires;
        public string Origin { get; } = origin;
        public string Username { get; } = username;
        public string Password { get; } = password;
        public bool CategoryNavigation { get; } = categoryNavigation;
        public string Platform { get; } = platform;
        // Category indexes are replaced atomically after a complete authorized
        // root, not mutated while a playback request may enumerate them.
        public List<PilotStream> Streams { get; set; } = streams;
        public List<PilotStream> MovieCategories { get; set; } = movieCategories;
        public List<PilotStream> SeriesCategories { get; set; } = seriesCategories;
        // Keep per-platform session tokens in RAM: TV apps may require a
        // different authoritative Mega DNS than Android for the same account.
        // Never serialize credentials or provider URLs to Jellyfin's index.
        public Dictionary<string, (string Token, string Origin, DateTime Expires)> PlatformSessions
            { get; } = new(StringComparer.Ordinal);
    }
    private static readonly object Gate = new();
    private static readonly Dictionary<(int Slot, bool SmartTv), PilotSnapshot> Pilots = new();

    public string Name => ChannelNameFor(_slot, _smartTv);
    public string Description => "Canais da subscrição Mega OTT autenticada (teste limitado).";
    public string DataVersion => "vivoapk-native-catalog-root-v16-scoped-folders";
    // Embedded local preview artwork only. NOT the official logo of any station.
    // Never download upstream logos, query external image URLs or store credentials.
    private const string ChannelCoverPngBase64 = "iVBORw0KGgoAAAANSUhEUgAAAIAAAACACAIAAABMXPacAAABjElEQVR42u3dO4oCQQBFUfdgKEYm4gYEt+CGXYHrMTEwMzBTlLa7iq5XfeCGQw28M9AfxFmttwfN2MoEAAAIAAABACAAAAQAgAAAEAAAAgBAAAAIAAABACAAAAQAgAAAEAAA6gpgf728iv4VPQBUGqj2+V0BFN+o6uH9XAPeZiqyVI0ze74Il92r8fUbvQsqtVr76zd9Gzpxu/anD3gOGD1iyvoBD2IjpgxaP+NJ+K9Bs9aPeRUxcNa49ZPeBf2+pYm44Yl/Gfdt5dz1896Gfm4dvX7q6+g+pp8KMOSPcTkBAAAAAAAA8wHsTudFBQAAAAAAAAAA8A1gczh2EwAAAAAAqAhwuz+GN/y0iT8DAACAxV4D/hoIAAAAAAAAAAAAAAAAAADMC/DjkHHHAgAAAAAAAAAAZAGUOg0AAAA+FeFTEQAAAPDhXAAAAAAAAAAAAAEAIAAANAeA/AsTAAIAoInvCs39GlEAAAAAAOAiLAAABACAAAAQAAACAEAAAAgAAAEAIAAABACAAPTVE+Jq1wctAnKeAAAAAElFTkSuQmCC";
    public string HomePageUrl => string.Empty;
    public ChannelParentalRating ParentalRating => ChannelParentalRating.GeneralAudience;

    internal static int? Stage(Guid owner, IReadOnlyList<MegaPreviewEntry> channels,
        string? origin, string username, string password, bool fullLive = false,
        bool categoryNavigation = false, string? sessionToken = null, string platform = "android",
        IReadOnlyList<MegaPreviewEntry>? movieCategories = null,
        IReadOnlyList<MegaPreviewEntry>? seriesCategories = null, DateTimeOffset? sessionExpiresAt = null)
    {
        if (owner == Guid.Empty ||
            (!categoryNavigation && channels.Count < 1) ||
            (categoryNavigation && channels.Count == 0 &&
                (movieCategories is null || movieCategories.Count == 0) &&
                (seriesCategories is null || seriesCategories.Count == 0)) ||
            channels.Count > (categoryNavigation ? 2000 : fullLive ? 20000 : 5) ||
            movieCategories is { Count: > 2000 } ||
            seriesCategories is { Count: > 2000 } ||
            string.IsNullOrWhiteSpace(origin) || string.IsNullOrWhiteSpace(username) ||
            string.IsNullOrWhiteSpace(password) ||
            !Uri.TryCreate(origin, UriKind.Absolute, out var uri) ||
            uri.Scheme is not ("http" or "https") ||
            !string.IsNullOrEmpty(uri.UserInfo) || !string.IsNullOrEmpty(uri.Query) ||
            !string.IsNullOrEmpty(uri.Fragment) || uri.AbsolutePath != "/")
            return null;

        lock (Gate)
        {
            // The channel database is global. A user's indexed items must
            // NEVER become visible to another person after snapshot expiry or
            // a Jellyfin restart. Persist ONLY the stable owner GUID binding.
            var plugin = Plugin.Instance;
            if (plugin is null)
                return null;
            var savedOwners = plugin.Configuration.ChannelSlotOwners;
            if (savedOwners is null || (savedOwners.Length != 0 &&
                                         savedOwners.Length != MaxChannels))
                return null;
            var reservations = new string[MaxChannels];
            Array.Copy(savedOwners, reservations, savedOwners.Length);
            var ownerKey = owner.ToString("N");
            var assignedSlot = Array.FindIndex(reservations,
                candidate => string.Equals(candidate, ownerKey, StringComparison.OrdinalIgnoreCase));
            var newReservation = assignedSlot == -1;
            if (newReservation)
                assignedSlot = Array.FindIndex(reservations, string.IsNullOrEmpty);
            if (assignedSlot == -1)
                return null;
            var family = IsSmartTv(platform);
            var now = DateTime.UtcNow;
            foreach (var expired in Pilots.Where(kv => kv.Value.Expires <= now)
                         .Select(kv => kv.Key).ToArray())
                Pilots.Remove(expired);
            // Reject inconsistent in-RAM state instead of changing subscriber owner.
            if (Pilots.TryGetValue((assignedSlot, family), out var occupied) &&
                occupied.Owner != owner)
                return null;
            var streams = new List<PilotStream>();
            foreach (var channel in channels)
            {
                if (channel.Id.Length is < 1 or > 64 ||
                    !channel.Id.All(char.IsAsciiDigit) ||
                    channel.Title.Length is < 1 or > 250)
                    continue;
                // No credential-bearing URLs in the channel item index.
                // Construct a direct HLS source only on authorized playback.
                streams.Add(new PilotStream(
                    categoryNavigation ? "cat:live:" + channel.Id : Guid.NewGuid().ToString("N"),
                    channel.Title, channel.Id));
            }
            static List<PilotStream> CategoryEntries(
                IReadOnlyList<MegaPreviewEntry>? values, string categoryKind)
            {
                var result = new List<PilotStream>();
                if (values is null)
                    return result;
                foreach (var value in values)
                {
                    if (value.Id.Length is < 1 or > 64 ||
                        !value.Id.All(char.IsAsciiDigit) ||
                        value.Title.Length is < 1 or > 250)
                        continue;
                    result.Add(new PilotStream(
                        "cat:" + categoryKind + ":" + value.Id,
                        value.Title, value.Id));
                }
                return result;
            }
            var movies = CategoryEntries(movieCategories, "vod");
            var series = CategoryEntries(seriesCategories, "series");
            if (streams.Count + movies.Count + series.Count == 0)
                return null;
            if (newReservation)
            {
                // No media URL or password ever enters the XML config file.
                reservations[assignedSlot] = ownerKey;
                plugin.Configuration.ChannelSlotOwners = reservations;
                try
                {
                    plugin.SaveConfiguration();
                }
                catch (IOException)
                {
                    plugin.Configuration.ChannelSlotOwners = savedOwners;
                    return null;
                }
                catch (UnauthorizedAccessException)
                {
                    plugin.Configuration.ChannelSlotOwners = savedOwners;
                    return null;
                }
            }
            var activeSnapshot = new PilotSnapshot(
                owner, DateTime.UtcNow.AddHours(12), origin, username, password,
                streams, categoryNavigation, platform,
                movies, series);
            if (!string.IsNullOrEmpty(sessionToken))
                activeSnapshot.PlatformSessions[platform] = (
                    sessionToken, origin, SessionRenewalDeadline(sessionExpiresAt));
            Pilots[(assignedSlot, family)] = activeSnapshot;
            return assignedSlot;
        }
    }

    private PilotSnapshot? ForUser(Guid user)
    {
        lock (Gate)
        {
            return Plugin.Instance?.Configuration.PilotLiveChannels == true &&
                Pilots.TryGetValue((_slot, _smartTv), out var p) && p.Owner == user &&
                p.Expires > DateTime.UtcNow ? p : null;
        }
    }

    internal bool OwnsActiveSnapshot(Guid userId) => ForUser(userId) is not null;

    internal async Task<long> NativeCatalogueAsync(Guid owner, string kind,
        Func<ChannelItemInfo, string, Task> onItem, CancellationToken ct)
    {
        var snapshot = ForUser(owner);
        if (snapshot is null || !snapshot.CategoryNavigation || kind is not ("live" or "vod" or "series"))
            throw new IOException("Native catalogue unavailable.");
        var session = await PlaybackSessionAsync(snapshot, snapshot.Platform, ct).ConfigureAwait(false);
        if (session is null || !string.Equals(session.Value.Origin.TrimEnd('/'),
                snapshot.Origin.TrimEnd('/'), StringComparison.OrdinalIgnoreCase))
            throw new IOException("Native catalogue source unavailable.");
        var result = await _resolver.StreamNativeCatalogueAsync(session.Value.Token, snapshot.Platform,
            kind, async row =>
            {
                ct.ThrowIfCancellationRequested();
                if (!ReferenceEquals(ForUser(owner), snapshot))
                    throw new IOException("Native catalogue session changed.");
                var entry = new ChannelItemInfo
                {
                    Id = kind switch
                    {
                        "series" => MediaIdPrefix + "folder:show:" + row.CategoryId + ":" + row.Id,
                        "vod" => MediaIdPrefix + "vod:" + row.CategoryId + ":" + row.Id
                            + ":" + (ValidExtension(row.Extension) ?? "unknown"),
                        _ => MediaIdPrefix + "live:" + row.CategoryId + ":" + row.Id,
                    },
                    Name = row.Title, Overview = row.Overview, ProductionYear = row.ProductionYear,
                    RunTimeTicks = row.RuntimeTicks,
                    ProviderIds = VivoapkArtworkReference.Metadata(row.ArtworkRef, snapshot.Platform),
                    Type = kind == "series" ? ChannelItemType.Folder : ChannelItemType.Media,
                    MediaType = ChannelMediaType.Video,
                    IsLiveStream = kind == "live",
                };
                if (kind == "series") entry.FolderType = ChannelFolderType.Series;
                else entry.ContentType = kind == "vod" ? ChannelMediaContentType.Movie : ChannelMediaContentType.Clip;
                await onItem(entry, row.CategoryName).ConfigureAwait(false);
            }, ct).ConfigureAwait(false);
        lock (Gate)
        {
            if (!ReferenceEquals(ForUser(owner), snapshot))
                throw new IOException("Native catalogue session changed.");
            // Do not narrow the existing authorization index on a response
            // containing rejected rows or an unrepresentable category.
            if (result.Rejected == 0 && result.Received > 0)
            {
                var categories = result.Categories.Select(x =>
                    new PilotStream("cat:" + kind + ":" + x.Id, x.Title, x.Id)).ToList();
                switch (kind)
                {
                    case "live": snapshot.Streams = categories; break;
                    case "vod": snapshot.MovieCategories = categories; break;
                    case "series": snapshot.SeriesCategories = categories; break;
                }
            }
        }
        return result.Rejected;
    }

    internal async Task<byte[]?> NativeArtworkAsync(Guid owner, string external,
        string reference, string platform, CancellationToken ct)
    {
        var snapshot = ForUser(owner);
        if (snapshot is null || IsSmartTv(platform) != _smartTv
            || !VivoapkArtworkReference.Valid(reference)) return null;
        var value = VivoapkNativePresentation.ForFamily(external, _smartTv);
        if (!value.StartsWith(MediaIdPrefix, StringComparison.Ordinal)) return null;
        var parts = value[MediaIdPrefix.Length..].Split(':');
        string kind, category, asset;
        string? episode = null;
        if (parts.Length >= 3 && parts[0] is "live" or "vod")
        {
            kind = parts[0]; category = parts[1]; asset = parts[2];
        }
        else if (parts.Length == 4 && parts[0] == "folder" && parts[1] == "show")
        {
            kind = "series"; category = parts[2]; asset = parts[3];
        }
        else if (parts.Length == 5 && parts[0] == "ep" && Digits(parts[3]))
        {
            kind = "series"; category = parts[1]; asset = parts[2]; episode = parts[3];
        }
        else return null;
        if (!Digits(category) || !Digits(asset) || !HasCategory(snapshot, kind, category)) return null;
        var session = await PlaybackSessionAsync(snapshot, platform, ct);
        if (session is null || !ReferenceEquals(ForUser(owner), snapshot)) return null;
        var bytes = await _resolver.ArtworkAsync(session.Value.Token, platform, kind, category,
            asset, ct, episode, reference).ConfigureAwait(false);
        return ReferenceEquals(ForUser(owner), snapshot) ? bytes : null;
    }

    internal async Task<MegaNativeDetails?> NativeDetailsAsync(Guid owner, string external, CancellationToken ct)
    {
        var snapshot = ForUser(owner);
        if (snapshot is null) return null;
        var value = VivoapkNativePresentation.ForFamily(external, _smartTv);
        if (!value.StartsWith(MediaIdPrefix, StringComparison.Ordinal)) return null;
        var parts = value[MediaIdPrefix.Length..].Split(':');
        string kind, category, asset;
        if (parts.Length >= 3 && parts[0] is "live" or "vod")
        {
            kind = parts[0]; category = parts[1]; asset = parts[2];
        }
        else if (parts.Length == 4 && parts[0] == "folder" && parts[1] == "show")
        {
            kind = "series"; category = parts[2]; asset = parts[3];
        }
        else return null;
        if (!Digits(category) || !Digits(asset) || !HasCategory(snapshot, kind, category)) return null;
        var session = await PlaybackSessionAsync(snapshot, snapshot.Platform, ct);
        if (session is null) return null;
        return await _resolver.DetailsAsync(session.Value.Token, snapshot.Platform, kind, category, asset, ct);
    }

    internal async Task<IReadOnlyList<MegaProgramme>> NativeProgrammesAsync(Guid owner, string external, CancellationToken ct)
    {
        var snapshot = ForUser(owner);
        if (snapshot is null) return Array.Empty<MegaProgramme>();
        var value = VivoapkNativePresentation.ForFamily(external, _smartTv);
        if (!value.StartsWith(MediaIdPrefix + "live:", StringComparison.Ordinal))
            return Array.Empty<MegaProgramme>();
        var parts = value[MediaIdPrefix.Length..].Split(':');
        if (parts.Length != 3 || !Digits(parts[1]) || !Digits(parts[2]) || !HasCategory(snapshot, "live", parts[1]))
            return Array.Empty<MegaProgramme>();
        var session = await PlaybackSessionAsync(snapshot, snapshot.Platform, ct);
        if (session is null) return Array.Empty<MegaProgramme>();
        return await _resolver.EpgAsync(session.Value.Token, snapshot.Platform, parts[1], parts[2], ct);
    }

    public string GetCacheKey(string? userId)
    {
        if (!Guid.TryParse(userId, out var id))
            return "denied";
        var snapshot = ForUser(id);
        if (snapshot is null)
            return "denied";
        return id.ToString("N") + ":" + snapshot.Expires.Ticks.ToString(CultureInfo.InvariantCulture);
    }

    public bool IsEnabledFor(string userId)
    {
        if (!Guid.TryParse(userId, out var id))
            return false;
        var snapshot = ForUser(id);
        // Visibility must follow the *requesting* official client. A fallback
        // to the stored login platform would expose both channel families to
        // the same device when the subscriber has also logged in elsewhere.
        return snapshot is not null && IsSmartTv(ClientPlatformHint()) == _smartTv;
    }

    public InternalChannelFeatures GetChannelFeatures() => new()
    {
        MediaTypes = new List<ChannelMediaType> { ChannelMediaType.Video },
        ContentTypes = new List<ChannelMediaContentType> {
            ChannelMediaContentType.Clip, ChannelMediaContentType.Movie,
            ChannelMediaContentType.Episode },
        SupportsSortOrderToggle = false,
        DefaultSortFields = new List<ChannelItemSortField> { ChannelItemSortField.Name },
        AutoRefreshLevels = 1
    };

    public async Task<ChannelItemResult> GetChannelItems(
        InternalChannelItemQuery query, CancellationToken cancellationToken)
    {
        var snapshot = ForUser(query.UserId);
        // ChannelManager reconciles missing items after a successful result.
        // Never represent denial or a failed refresh as an authoritative empty list.
        if (snapshot is null)
            throw new ResourceNotFoundException("Channel catalogue unavailable");
        var folderId = query.FolderId;
        var folderPrefix = MediaIdPrefix + "folder:";
        if (!string.IsNullOrEmpty(folderId))
        {
            if (!folderId.StartsWith(folderPrefix, StringComparison.Ordinal))
                throw new ResourceNotFoundException("Channel folder unavailable");
            folderId = folderId[folderPrefix.Length..];
            if (folderId.Length == 0)
                throw new ResourceNotFoundException("Channel folder unavailable");
        }
        List<ChannelItemInfo> list;
        if (!snapshot.CategoryNavigation)
        {
            list = snapshot.Streams.Select(stream => new ChannelItemInfo
            {
                Id = stream.ExternalId,
                Name = stream.Title,
                Type = ChannelItemType.Media,
                MediaType = ChannelMediaType.Video,
                ContentType = ChannelMediaContentType.Clip,
                IsLiveStream = true
            }).ToList();
        }
        else if (string.IsNullOrEmpty(folderId))
        {
            // This first-level folder deliberately prevents Jellyfin's
            // GetLatestChannelItems automatic one-level refresh from eagerly
            // downloading every provider category's streams.
            list = new List<ChannelItemInfo>();
            foreach (var (id, name, entries) in new[]
            {
                ("vivo:live-root", "TV ao vivo", snapshot.Streams),
                ("vivo:vod-root", "Filmes", snapshot.MovieCategories),
                ("vivo:series-root", "Séries", snapshot.SeriesCategories)
            })
            {
                if (entries.Count == 0)
                    continue;
                list.Add(new ChannelItemInfo
                {
                    Id = folderPrefix + id, Name = name,
                    Type = ChannelItemType.Folder,
                    FolderType = ChannelFolderType.Container,
                    MediaType = ChannelMediaType.Video
                });
            }
        }
        else if (folderId is "vivo:live-root" or "vivo:vod-root" or "vivo:series-root")
        {
            var entries = folderId switch
            {
                "vivo:vod-root" => snapshot.MovieCategories,
                "vivo:series-root" => snapshot.SeriesCategories,
                _ => snapshot.Streams
            };
            list = entries.Select(category => new ChannelItemInfo
            {
                Id = folderPrefix + category.ExternalId, Name = category.Title,
                Type = ChannelItemType.Folder,
                FolderType = ChannelFolderType.Container,
                MediaType = ChannelMediaType.Video
            }).ToList();
        }
        else if (folderId.StartsWith("cat:", StringComparison.Ordinal))
        {
            var parts = folderId.Split(':');
            if (parts.Length != 3 || !Digits(parts[2]))
                throw new ResourceNotFoundException("Channel folder unavailable");
            var kind = parts[1];
            var authorized = KindCategories(snapshot, kind);
            var category = authorized?.FirstOrDefault(entry =>
                string.Equals(entry.ExternalId, folderId, StringComparison.Ordinal));
            if (category is null)
                throw new ResourceNotFoundException("Channel folder unavailable");
            var entries = await FetchCategoryItemsAsync(
                snapshot, category.ProviderId, kind, cancellationToken)
                .ConfigureAwait(false);
            if (entries is null)
                throw new IOException("Channel catalogue refresh unavailable");
            list = new List<ChannelItemInfo>(entries.Count);
            foreach (var entry in entries)
            {
                if (!Digits(entry.Id))
                    continue;
                if (kind == "series")
                {
                    list.Add(new ChannelItemInfo
                    {
                        Id = folderPrefix + "show:" + category.ProviderId + ":" + entry.Id,
                        Name = entry.Title,
                        ProviderIds = VivoapkArtworkReference.Metadata(entry.ArtworkRef, snapshot.Platform),
                        Type = ChannelItemType.Folder,
                        FolderType = ChannelFolderType.Series,
                        MediaType = ChannelMediaType.Video
                    });
                }
                else
                {
                    var ext = kind == "vod" ? ValidExtension(entry.Extension) : null;
                    list.Add(new ChannelItemInfo
                    {
                        Id = kind == "live"
                            ? MediaIdPrefix + "live:" + category.ProviderId + ":" + entry.Id
                            : MediaIdPrefix + "vod:" + category.ProviderId + ":" + entry.Id
                                + ":" + (ext ?? "unknown"),
                        Name = entry.Title,
                        ProviderIds = VivoapkArtworkReference.Metadata(entry.ArtworkRef, snapshot.Platform),
                        Type = ChannelItemType.Media,
                        MediaType = ChannelMediaType.Video,
                        ContentType = kind == "live"
                            ? ChannelMediaContentType.Clip : ChannelMediaContentType.Movie,
                        IsLiveStream = kind == "live"
                    });
                }
            }
        }
        else if (folderId.StartsWith("show:", StringComparison.Ordinal))
        {
            var parts = folderId.Split(':');
            if (parts.Length != 3 || !Digits(parts[1]) || !Digits(parts[2]) ||
                !HasCategory(snapshot, "series", parts[1]))
                throw new ResourceNotFoundException("Channel folder unavailable");
            var detail = await FetchSeriesAsync(snapshot, parts[1], parts[2],
                cancellationToken).ConfigureAwait(false);
            if (detail is null)
                throw new IOException("Channel series refresh unavailable");
            list = SeriesSeasons(detail, folderPrefix, parts[1], parts[2]);
        }
        else if (folderId.StartsWith("season:", StringComparison.Ordinal))
        {
            var parts = folderId.Split(':');
            if (parts.Length != 4 || !Digits(parts[1]) || !Digits(parts[2]) ||
                !Digits(parts[3]) || !HasCategory(snapshot, "series", parts[1]))
                throw new ResourceNotFoundException("Channel folder unavailable");
            var detail = await FetchSeriesAsync(snapshot, parts[1], parts[2],
                cancellationToken).ConfigureAwait(false);
            if (detail is null)
                throw new IOException("Channel series refresh unavailable");
            if (!detail.Seasons.Any(x =>
                    string.Equals(x.Id, parts[3], StringComparison.Ordinal)))
                throw new ResourceNotFoundException("Channel folder unavailable");
            list = SeriesEpisodes(detail, parts[1], parts[2], parts[3], snapshot.Platform);
        }
        else
        {
            throw new ResourceNotFoundException("Channel folder unavailable");
        }
        if (!ReferenceEquals(ForUser(query.UserId), snapshot))
            throw new IOException("Channel catalogue changed during refresh");
        var total = list.Count;
        if (query.StartIndex is > 0)
            list = list.Skip(query.StartIndex.Value).ToList();
        if (query.Limit is > 0)
            list = list.Take(query.Limit.Value).ToList();
        return new ChannelItemResult { Items = list, TotalRecordCount = total };
    }

    // A single authorized get_series_info response already includes every
    // season and episode. Reuse those rows rather than repeating the same
    // provider request for each season.
    internal async Task<IReadOnlyList<(ChannelItemInfo Season, List<ChannelItemInfo> Episodes)>>
        NativeSeriesHierarchyAsync(Guid owner, string external, CancellationToken ct)
    {
        var snapshot = ForUser(owner);
        var prefix = MediaIdPrefix + "folder:show:";
        var source = VivoapkNativePresentation.ForFamily(external, _smartTv);
        if (snapshot is null || !source.StartsWith(prefix, StringComparison.Ordinal))
            throw new ResourceNotFoundException("Channel series unavailable");
        var parts = source[prefix.Length..].Split(':');
        if (parts.Length != 2 || !Digits(parts[0]) || !Digits(parts[1])
            || !HasCategory(snapshot, "series", parts[0]))
            throw new ResourceNotFoundException("Channel series unavailable");
        var detail = await FetchSeriesAsync(snapshot, parts[0], parts[1], ct).ConfigureAwait(false);
        if (detail is null || !ReferenceEquals(ForUser(owner), snapshot))
            throw new IOException("Channel series refresh unavailable");
        var result = new List<(ChannelItemInfo, List<ChannelItemInfo>)>();
        foreach (var season in SeriesSeasons(detail, MediaIdPrefix + "folder:", parts[0], parts[1]))
        {
            var seasonId = season.Id[(season.Id.LastIndexOf(':') + 1)..];
            result.Add((season, SeriesEpisodes(detail, parts[0], parts[1], seasonId, snapshot.Platform)));
        }
        return result;
    }

    private static List<ChannelItemInfo> SeriesSeasons(MegaSeriesInfo detail, string folderPrefix,
        string categoryId, string seriesId)
        => detail.Seasons.Select(season => new ChannelItemInfo
        {
            Id = folderPrefix + "season:" + categoryId + ":" + seriesId + ":" + season.Id,
            Name = season.Title,
            Type = ChannelItemType.Folder,
            FolderType = ChannelFolderType.Season,
            MediaType = ChannelMediaType.Video,
            // Match the same season identifier used for episode ParentIndexNumber.
            // Otherwise Jellyfin can synthesize a second season during metadata refresh.
            IndexNumber = int.TryParse(season.Id, NumberStyles.None, CultureInfo.InvariantCulture,
                out var seasonNumber) ? seasonNumber : null,
            SeriesName = detail.Title
        }).ToList();

    private List<ChannelItemInfo> SeriesEpisodes(MegaSeriesInfo detail, string categoryId,
        string seriesId, string seasonId, string platform)
        => detail.Episodes
            .Where(episode => string.Equals(
                episode.SeasonId, seasonId, StringComparison.Ordinal))
            .Select(episode => new ChannelItemInfo
            {
                Id = MediaIdPrefix + "ep:" + categoryId + ":" + seriesId + ":" + episode.Id
                    + ":" + (ValidExtension(episode.Extension) ?? "unknown"),
                Name = episode.Title,
                ProviderIds = VivoapkArtworkReference.Metadata(episode.ArtworkRef, platform),
                Type = ChannelItemType.Media,
                MediaType = ChannelMediaType.Video,
                ContentType = ChannelMediaContentType.Episode,
                IsLiveStream = false,
                SeriesName = detail.Title,
                IndexNumber = int.TryParse(episode.EpisodeNumber, out var epnum)
                    ? epnum : null,
                ParentIndexNumber = int.TryParse(seasonId, out var season)
                    ? season : null
            }).ToList();

    private static bool Digits(string? value)
        => !string.IsNullOrEmpty(value) && value.Length <= 64 &&
            value.All(char.IsAsciiDigit);

    private static string? ValidExtension(string? value)
        => !string.IsNullOrEmpty(value) && value.Length <= 12 &&
            value.All(char.IsAsciiLetterOrDigit)
            ? value.ToLowerInvariant() : null;

    private static List<PilotStream>? KindCategories(PilotSnapshot snapshot, string kind)
        => kind switch
        {
            "live" => snapshot.Streams,
            "vod" => snapshot.MovieCategories,
            "series" => snapshot.SeriesCategories,
            _ => null
        };

    private static bool HasCategory(PilotSnapshot snapshot, string kind, string categoryId)
        => KindCategories(snapshot, kind)?.Any(x =>
            string.Equals(x.ProviderId, categoryId, StringComparison.Ordinal)) == true;

    private async Task<IReadOnlyList<MegaPreviewEntry>?> FetchCategoryItemsAsync(
        PilotSnapshot snapshot, string categoryId, string kind,
        CancellationToken cancellationToken)
    {
        // Renew before expiry using the same per-platform session as playback.
        // Do not turn every denial/timeout into another login and catalogue call.
        var session = await PlaybackSessionAsync(snapshot, snapshot.Platform, cancellationToken)
            .ConfigureAwait(false);
        if (session is null || !string.Equals(session.Value.Origin.TrimEnd('/'),
                snapshot.Origin.TrimEnd('/'), StringComparison.OrdinalIgnoreCase))
            return null;
        return await _resolver.CategoryItemsAsync(session.Value.Token, categoryId,
            cancellationToken, snapshot.Platform, kind, includeArtwork: true).ConfigureAwait(false);
    }

    private async Task<MegaSeriesInfo?> FetchSeriesAsync(
        PilotSnapshot snapshot, string categoryId, string seriesId,
        CancellationToken cancellationToken)
    {
        var session = await PlaybackSessionAsync(snapshot, snapshot.Platform, cancellationToken)
            .ConfigureAwait(false);
        if (session is null || !string.Equals(session.Value.Origin.TrimEnd('/'),
                snapshot.Origin.TrimEnd('/'), StringComparison.OrdinalIgnoreCase))
            return null;
        return await _resolver.SeriesDetailAsync(session.Value.Token, categoryId, seriesId,
            snapshot.Platform, cancellationToken, includeArtwork: true).ConfigureAwait(false);
    }

    private string ClientPlatformHint()
    {
        var headers = _httpContextAccessor?.HttpContext?.Request.Headers;
        if (headers is null)
            return "android";
        return JellyfinClientPlatformDetector.FromHeaders(
            string.Concat(headers["X-Emby-Authorization"].ToString(), " ",
                headers["Authorization"].ToString()),
            headers["User-Agent"].ToString());
    }

    private string RequestPlatform(PilotSnapshot snapshot)
    {
        var hinted = ClientPlatformHint();
        // Jellyfin may invoke a source callback without the original device
        // headers; never cross a channel's immutable DNS family.
        return IsSmartTv(hinted) == _smartTv ? hinted : snapshot.Platform;
    }

    // Never use a token beyond the signed-session deadline provided by our
    // backend. Renew early without extending the 12-hour in-memory snapshot.
    internal static DateTime SessionRenewalDeadline(DateTimeOffset? expiry)
    {
        var bound = DateTime.UtcNow.AddMinutes(4);
        return expiry is { } actual && actual.UtcDateTime.AddSeconds(-10) < bound
            ? actual.UtcDateTime.AddSeconds(-10) : bound;
    }

    private async Task<(string Token, string Origin)?> PlaybackSessionAsync(
        PilotSnapshot snapshot, string platform, CancellationToken cancellationToken)
    {
        lock (Gate)
        {
            if (Pilots.TryGetValue((_slot, _smartTv), out var active) &&
                ReferenceEquals(snapshot, active) && snapshot.Expires > DateTime.UtcNow &&
                snapshot.PlatformSessions.TryGetValue(platform, out var known) &&
                known.Expires > DateTime.UtcNow)
                return (known.Token, known.Origin);
        }
        var verified = await _resolver.ResolveAsync(
            snapshot.Username, snapshot.Password, cancellationToken, platform)
            .ConfigureAwait(false);
        if (verified?.SessionToken is null ||
            !SafeSourceOrigin(verified.Origin) || (NativePrivatePlaybackMode.Required &&
                (verified.ExpiresAt is null || verified.ExpiresAt <= DateTimeOffset.UtcNow)))
            return null;
        lock (Gate)
        {
            if (!Pilots.TryGetValue((_slot, _smartTv), out var active) ||
                !ReferenceEquals(snapshot, active) ||
                snapshot.Expires <= DateTime.UtcNow)
                return null;
            snapshot.PlatformSessions[platform] = (
                verified.SessionToken, verified.Origin!, SessionRenewalDeadline(verified.ExpiresAt));
        }
        return (verified.SessionToken, verified.Origin!);
    }

    private static bool SafeSourceOrigin(string? value)
    {
        if (string.IsNullOrEmpty(value) ||
            !Uri.TryCreate(value, UriKind.Absolute, out var uri) ||
            uri.Scheme is not ("http" or "https") ||
            !string.IsNullOrEmpty(uri.UserInfo) ||
            !string.IsNullOrEmpty(uri.Query) ||
            !string.IsNullOrEmpty(uri.Fragment) ||
            uri.AbsolutePath != "/")
            return false;
        return true;
    }

    public async Task<IEnumerable<MediaSourceInfo>> GetChannelItemMediaInfo(
        string id, CancellationToken cancellationToken)
    {
        var http = _httpContextAccessor?.HttpContext;
        if (VivoapkNativePresentation.Enabled && !NativePrivatePlaybackMode.PrivateRoutes)
            return Array.Empty<MediaSourceInfo>();
        if (VivoapkNativePresentation.Enabled && NativePrivatePlaybackMode.IsNativeProjection(http))
        {
            var smartTv = IsSmartTv(ClientPlatformHint());
            var external = VivoapkNativePresentation.ForFamily(id, smartTv);
            if (smartTv != _smartTv)
            {
                var target = http?.RequestServices.GetServices<IChannel>()
                    .OfType<VivoapkLivePreviewChannel>()
                    .FirstOrDefault(c => c._slot == _slot && c._smartTv == smartTv);
                var owner = NativePlaybackAuthorization.AuthenticatedOwner(http?.User);
                if (target is null || http is null || !target.OwnsActiveSnapshot(owner) ||
                    !NativePrivatePlaybackMode.CanBind(http, owner, id))
                    return Array.Empty<MediaSourceInfo>();
                NativePrivatePlaybackMode.EnterSourceScope(http, owner, external, nativeProjection: true);
                return await target.GetChannelItemMediaInfo(external, cancellationToken).ConfigureAwait(false);
            }
            if (http is not null && id != external)
            {
                var owner = NativePlaybackAuthorization.AuthenticatedOwner(http.User);
                if (!NativePrivatePlaybackMode.CanBind(http, owner, id))
                    return Array.Empty<MediaSourceInfo>();
                NativePrivatePlaybackMode.EnterSourceScope(http, owner, external, nativeProjection: true);
                id = external;
            }
        }
        PilotSnapshot? snapshot;
        lock (Gate)
        {
            snapshot = Plugin.Instance?.Configuration.PilotLiveChannels == true &&
                Pilots.TryGetValue((_slot, _smartTv), out var stored) &&
                stored.Expires > DateTime.UtcNow ? stored : null;
        }
        if (snapshot is null)
            return Array.Empty<MediaSourceInfo>();
        if (NativePrivatePlaybackMode.Required
            && (!snapshot.CategoryNavigation || !NativePrivatePlaybackMode.CanBind(
                _httpContextAccessor?.HttpContext, snapshot.Owner, id)))
            return Array.Empty<MediaSourceInfo>();
        if (NativePlaybackLab.Enabled && !NativePrivatePlaybackMode.Required &&
            (!NativePlaybackLab.IsFixtureAccount(snapshot.Username) ||
             NativePlaybackLab.AuthenticatedOwner(_httpContextAccessor?.HttpContext?.User) != snapshot.Owner ||
             !snapshot.CategoryNavigation))
            return Array.Empty<MediaSourceInfo>();
        if (!snapshot.CategoryNavigation)
        {
            // Legacy bounded one-subscriber preview remains unchanged.
            var pilot = snapshot.Streams.FirstOrDefault(x =>
                string.Equals(x.ExternalId, id, StringComparison.Ordinal));
            return pilot is null
                ? Array.Empty<MediaSourceInfo>() : LiveSourceVariants(
                    Source(snapshot, pilot), pilot.ExternalId);
        }

        // No indexed source is trusted at playback: the backend revalidates
        // provider entitlement and exact category/item membership each time.
        // This rejects guessed IDs and revoked subscriptions.
        var prefix = MediaIdPrefix;
        if (!id.StartsWith(prefix, StringComparison.Ordinal))
            return Array.Empty<MediaSourceInfo>();
        var parts = id[prefix.Length..].Split(':');
        string kind;
        string categoryId;
        string providerId;
        string? extension = null;
        string? seriesId = null;
        if (parts.Length == 3 && parts[0] == "live" &&
            Digits(parts[1]) && Digits(parts[2]))
        {
            kind = "live"; categoryId = parts[1]; providerId = parts[2];
        }
        else if (parts.Length == 4 && parts[0] == "vod" &&
            Digits(parts[1]) && Digits(parts[2]) &&
            ValidExtension(parts[3]) == parts[3] && parts[3] != "unknown")
        {
            kind = "vod"; categoryId = parts[1]; providerId = parts[2];
            extension = parts[3];
        }
        else if (parts.Length == 5 && parts[0] == "ep" &&
            Digits(parts[1]) && Digits(parts[2]) && Digits(parts[3]) &&
            ValidExtension(parts[4]) == parts[4] && parts[4] != "unknown")
        {
            kind = "series"; categoryId = parts[1]; seriesId = parts[2];
            providerId = parts[3]; extension = parts[4];
        }
        else
            return Array.Empty<MediaSourceInfo>();

        if (!HasCategory(snapshot, kind, categoryId))
            return Array.Empty<MediaSourceInfo>();
        var platform = RequestPlatform(snapshot);
        var session = await PlaybackSessionAsync(snapshot, platform, cancellationToken)
            .ConfigureAwait(false);
        if (session is null)
            return Array.Empty<MediaSourceInfo>();

        // Private admission already revalidates the signed subscription,
        // exact category, asset and series/episode membership at the backend.
        // Do not download the same provider catalogue again in this plugin.
        // Source format comes from the admitted origin and observed bytes.
        if (NativePrivatePlaybackMode.Required)
        {
            var transport = _httpContextAccessor?.HttpContext?.RequestServices
                .GetRequiredService<PrivateNativeHls>();
            var source = transport is null || string.IsNullOrEmpty(session.Value.Token) ? null
                : await NativePrivatePlaybackMode.CreateSourceAsync(transport, snapshot.Owner,
                    session.Value.Token, categoryId, providerId, platform, kind, seriesId,
                    cancellationToken, nativeProjection: NativePrivatePlaybackMode.IsNativeProjection(http))
                    .ConfigureAwait(false);
            return source is null ? Array.Empty<MediaSourceInfo>() : new[] { source };
        }

        // Legacy non-private mode retains its own exact membership check.
        if (kind == "series")
        {
            var detail = await _resolver.SeriesDetailAsync(
                session.Value.Token, categoryId, seriesId!, platform,
                cancellationToken).ConfigureAwait(false);
            if (detail is null || !detail.Episodes.Any(ep =>
                    string.Equals(ep.Id, providerId, StringComparison.Ordinal) &&
                    string.Equals(ValidExtension(ep.Extension), extension,
                        StringComparison.OrdinalIgnoreCase)))
                return Array.Empty<MediaSourceInfo>();
        }
        else
        {
            var entries = await _resolver.CategoryItemsAsync(
                session.Value.Token, categoryId, cancellationToken,
                platform, kind).ConfigureAwait(false);
            if (entries is null || !entries.Any(entry =>
                    string.Equals(entry.Id, providerId, StringComparison.Ordinal) &&
                    (kind == "live" ||
                     string.Equals(ValidExtension(entry.Extension), extension,
                         StringComparison.OrdinalIgnoreCase))))
                return Array.Empty<MediaSourceInfo>();
        }

        // Legacy default policy is unchanged until the host explicitly opts in.
        if (NativePlaybackLab.Enabled)
        {
#if VIVOAPK_NATIVE_PLAYBACK_LAB
            if (PrivateHlsNativeLab.Enabled)
            {
                var privateLab = _httpContextAccessor?.HttpContext?.RequestServices
                    .GetRequiredService<PrivateNativeHls>();
                var privateSource = privateLab is null ? null : await PrivateHlsNativeLab.CreateSourceAsync(
                    privateLab, snapshot.Owner, snapshot.Username, session.Value.Token, session.Value.Origin,
                    kind, categoryId, providerId, seriesId, extension, platform, cancellationToken)
                    .ConfigureAwait(false);
                return privateSource is null ? Array.Empty<MediaSourceInfo>() : new[] { privateSource };
            }
#endif
            var fixture = NativePlaybackLab.CreateSource(session.Value.Origin, kind, providerId);
            return fixture is null ? Array.Empty<MediaSourceInfo>() : new[] { fixture };
        }
        var direct = DirectSource(snapshot, session.Value.Origin, providerId, kind, extension);
        return kind == "live" ? LiveSourceVariants(direct, id) : new[] { direct };
    }

    // Jellyfin 12.4 rejects any HLS manifest container for server-side Direct
    // Play (StreamBuilder.ManifestContainers), even for a remote direct URL.
    // Supply two descriptors for the SAME authorized .m3u8 provider playlist:
    // native MPEG-TS and an HLS.js Web compatibility descriptor using MP4
    // decoder capabilities. The latter's MP4 is a client negotiation hint,
    // NOT a claim that the HLS segments are MP4. TranscodingSubProtocol=hls
    // selects the actual HLS parser. No media, proxy, or remux touches the VPS.
    // A stable public ID also avoids hashing a credential-bearing Path.
    private static MediaSourceInfo[] LiveSourceVariants(
        MediaSourceInfo native, string externalId)
    {
        var web = new MediaSourceInfo
        {
            Id = "hls:" + externalId,
            Name = native.Name + " (HLS)",
            Path = native.Path,
            Protocol = MediaProtocol.Http,
            IsRemote = true,
            IsInfiniteStream = true,
            Container = "mp4",
            TranscodingSubProtocol = MediaStreamProtocol.hls,
            MediaStreams = new List<MediaStream>(native.MediaStreams),
            SupportsDirectPlay = true,
            SupportsDirectStream = false,
            SupportsTranscoding = false,
            SupportsProbing = false,
            RequiresOpening = false,
            RequiresClosing = false
        };
        return new[] { native, web };
    }

    private static MediaSourceInfo DirectSource(
        PilotSnapshot snapshot, string origin, string providerId,
        string kind, string? extension)
    {
        var folder = kind switch
        {
            "vod" => "movie",
            "series" => "series",
            _ => "live"
        };
        var ext = kind == "live" ? "m3u8" : extension!;
        var uri = origin.TrimEnd('/') + "/" + folder + "/"
            + Uri.EscapeDataString(snapshot.Username) + "/"
            + Uri.EscapeDataString(snapshot.Password) + "/"
            + Uri.EscapeDataString(providerId) + "." + ext;
        var mp4 = string.Equals(ext, "mp4", StringComparison.OrdinalIgnoreCase);
        var isLive = kind == "live";
        return new MediaSourceInfo
        {
            Name = kind switch
            {
                "live" => "TV ao vivo",
                "vod" => "Filme",
                _ => "Episódio"
            },
            Path = uri,
            Protocol = MediaProtocol.Http,
            IsRemote = true,
            IsInfiniteStream = isLive,
            Container = isLive ? "mpegts" : ext,
            // The source Path is the provider HLS playlist; the segments are MPEG-TS.
            // Jellyfin Web uses this protocol hint to select hls.js rather than
            // treating the remote .m3u8 as a progressive MPEG-TS file.
            // This is metadata only: no relay, remux, or transcoding via Jellyfin.
            TranscodingSubProtocol = isLive ? MediaStreamProtocol.hls : MediaStreamProtocol.http,
            MediaStreams = isLive || mp4 ? new List<MediaStream>
            {
                new() { Index = 0, Type = MediaStreamType.Video, Codec = "h264" },
                new() { Index = 1, Type = MediaStreamType.Audio, Codec = "aac" }
            } : new List<MediaStream>(),
            SupportsDirectPlay = true,
            SupportsDirectStream = false,
            SupportsTranscoding = false,
            SupportsProbing = false,
            RequiresOpening = false,
            RequiresClosing = false
        };
    }

    private static MediaSourceInfo Source(PilotSnapshot owner, PilotStream stream) => new()
    {
        Name = stream.Title,
        Path = owner.Origin.TrimEnd('/') + "/live/"
            + Uri.EscapeDataString(owner.Username) + "/"
            + Uri.EscapeDataString(owner.Password) + "/"
            + Uri.EscapeDataString(stream.ProviderId) + ".m3u8",
        Protocol = MediaProtocol.Http,
        IsRemote = true,
        IsInfiniteStream = true,
        // HLS is the delivery protocol; MPEG-TS is the media container in its
        // segments. The bounded Portugal pilot was measured against the real
        // provider (H.264/AAC). Android negotiates containers/codecs before it
        // opens the URL: a playlist extension and an empty stream list cause
        // Jellyfin to reject otherwise playable media for its device profile.
        Container = "mpegts",
        // HTTP Direct Play uses the provider HLS manifest, not an HTTP TS stream.
        // Keep MPEG-TS as the segment container for device-profile negotiation.
        TranscodingSubProtocol = MediaStreamProtocol.hls,
        MediaStreams = new List<MediaStream>
        {
            new() { Index = 0, Type = MediaStreamType.Video, Codec = "h264" },
            new() { Index = 1, Type = MediaStreamType.Audio, Codec = "aac" }
        },
        SupportsDirectPlay = true,
        SupportsDirectStream = false,
        SupportsTranscoding = false,
        SupportsProbing = false,
        RequiresOpening = false,
        RequiresClosing = false
    };

    public Task<DynamicImageResponse> GetChannelImage(
        ImageType type, CancellationToken cancellationToken)
    {
        if (type is not (ImageType.Primary or ImageType.Thumb))
            return Task.FromResult(new DynamicImageResponse { HasImage = false });
        return Task.FromResult(new DynamicImageResponse
        {
            HasImage = true,
            Stream = new MemoryStream(Convert.FromBase64String(ChannelCoverPngBase64), writable: false),
            Format = MediaBrowser.Model.Drawing.ImageFormat.Png
        });
    }

    public IEnumerable<ImageType> GetSupportedChannelImages()
        => new[] { ImageType.Primary, ImageType.Thumb };
}
