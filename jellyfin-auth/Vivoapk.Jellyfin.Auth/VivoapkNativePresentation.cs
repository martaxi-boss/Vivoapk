using System.Collections.Concurrent;
using System.Threading.Channels;
using Jellyfin.Data;
using Jellyfin.Data.Enums;
using Jellyfin.Database.Implementations.Entities;
using Jellyfin.Database.Implementations.Enums;
using MediaBrowser.Common.Configuration;
using MediaBrowser.Controller.Channels;
using MediaBrowser.Controller.Entities;
using MediaBrowser.Controller.Entities.Movies;
using MediaBrowser.Controller.Entities.TV;
using MediaBrowser.Controller.Library;
using MediaBrowser.Controller.LiveTv;
using MediaBrowser.Model.Channels;
using MediaBrowser.Model.Configuration;
using MediaBrowser.Model.Entities;
using MediaBrowser.Model.LiveTv;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;
using Channel = MediaBrowser.Controller.Channels.Channel;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>
/// Materializes actual Jellyfin entities. No response rewriting, provider URLs,
/// media files or credentials are used to manufacture client library views.
/// Indexing runs outside the authentication and playback request paths.
/// </summary>
public sealed class VivoapkNativePresentation : BackgroundService
{
    private static bool _registered;
    internal const string Marker = "vivoapk-native-v1";
    internal const string SlotTagPrefix = "vivoapk-subscriber-slot-";
    internal const string TvServiceName = "VivoAPK Mega OTT";
    private readonly ILibraryManager _library;
    private readonly IUserManager _users;
    private readonly IApplicationPaths _paths;
    private readonly ILiveTvManager _liveTv;
    private readonly IChannelManager _channelManager;
    private readonly VivoapkLivePreviewChannel[] _channels;
    private readonly ILogger<VivoapkNativePresentation> _logger;
    private readonly System.Threading.Channels.Channel<Guid> _queue =
        System.Threading.Channels.Channel.CreateBounded<Guid>(64);
    private readonly ConcurrentDictionary<Guid, byte> _pending = new();

    public VivoapkNativePresentation(ILibraryManager library, IUserManager users,
        IApplicationPaths paths, ILiveTvManager liveTv, IChannelManager channelManager, IEnumerable<IChannel> channels,
        ILogger<VivoapkNativePresentation> logger)
    {
        _library = library;
        _users = users;
        _paths = paths;
        _liveTv = liveTv;
        _channelManager = channelManager;
        _channels = channels.OfType<VivoapkLivePreviewChannel>().ToArray();
        _logger = logger;
    }

    internal static bool Enabled => _registered && Plugin.Instance?.Configuration is
        { Enabled: true, CategoryNavigation: true, NativePresentation: true };

    // Plugins are constructed after service registration. Read only this
    // operator opt-in before registering a native TV service; registering it
    // unconditionally would expose an empty Live TV view when disabled.
    internal static bool ConfigureFromHost(IApplicationPaths paths)
    {
        try
        {
            var file = Path.Combine(paths.PluginConfigurationsPath, "Jellyfin.Plugin.VivoapkMegaAuth.xml");
            if (!File.Exists(file) || new FileInfo(file).Length > 65536)
                return _registered = false;
            using var reader = System.Xml.XmlReader.Create(file, new System.Xml.XmlReaderSettings
                { DtdProcessing = System.Xml.DtdProcessing.Prohibit, XmlResolver = null });
            var root = System.Xml.Linq.XDocument.Load(reader).Root;
            return _registered = root?.Elements().Any(e =>
                e.Name.LocalName == "NativePresentation" && e.Value == "true") == true;
        }
        catch (Exception ex) when (ex is IOException or UnauthorizedAccessException or System.Xml.XmlException)
        {
            return _registered = false;
        }
    }

    internal static string SlotTag(int slot) => SlotTagPrefix + slot;

    internal static void ApplyIsolationPolicy(User user, int slot)
    {
        if (slot is < 0 or >= VivoapkLivePreviewChannel.MaxChannels)
            throw new InvalidOperationException("Invalid native owner slot.");
        var blocked = user.GetPreference(PreferenceKind.BlockedTags)
            .Where(t => !t.StartsWith(SlotTagPrefix, StringComparison.Ordinal))
            .Concat(Enumerable.Range(0, VivoapkLivePreviewChannel.MaxChannels)
                .Where(i => i != slot).Select(SlotTag)).ToArray();
        user.SetPreference(PreferenceKind.BlockedTags, blocked);
        user.SetPermission(PermissionKind.EnableAllFolders, false);
        user.SetPermission(PermissionKind.EnableLiveTvAccess, true);
        user.SetPermission(PermissionKind.EnableLiveTvManagement, false);
    }

    internal static bool IsManaged(BaseItem item) => item.Tags.Contains(Marker,
        StringComparer.Ordinal);

    internal static string CanonicalExternalId(string value) =>
        value.Replace(":tv:", ":general:", StringComparison.Ordinal);

    internal static string ForFamily(string value, bool smartTv) => smartTv
        ? value.Replace(":general:", ":tv:", StringComparison.Ordinal)
        : CanonicalExternalId(value);

    public void Enqueue(Guid owner)
    {
        if (!Enabled || !_pending.TryAdd(owner, 0))
            return;
        if (!_queue.Writer.TryWrite(owner))
            _pending.TryRemove(owner, out _);
    }

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        await foreach (var owner in _queue.Reader.ReadAllAsync(stoppingToken))
        {
            try
            {
                using var deadline = CancellationTokenSource.CreateLinkedTokenSource(stoppingToken);
                deadline.CancelAfter(TimeSpan.FromMinutes(2));
                await SynchronizeAsync(owner, deadline.Token).ConfigureAwait(false);
            }
            catch (OperationCanceledException) when (!stoppingToken.IsCancellationRequested)
            {
                _logger.LogWarning("Native catalogue synchronization reached its time budget.");
            }
            catch (Exception ex) when (ex is not OperationCanceledException)
            {
                // Upstream errors can contain private source details. Only the
                // constant diagnostic is logged; do not interpolate exceptions.
                _logger.LogWarning("Native catalogue synchronization unavailable ({FailureType}); existing index preserved.",
                    ex.GetType().Name);
            }
            finally
            {
                _pending.TryRemove(owner, out _);
            }
        }
    }

    internal async Task SynchronizeAsync(Guid owner, CancellationToken ct)
    {
        if (!Enabled)
            return;
        var user = _users.GetUserById(owner);
        var channel = _channels.FirstOrDefault(c => c.OwnsActiveSnapshot(owner));
        if (user is null || channel is null || user.HasPermission(PermissionKind.IsAdministrator)
            || user.AuthenticationProviderId != typeof(MegaAuthenticationProvider).FullName)
            return;
        var slot = channel.NativeSlot;
        var sourceId = _library.GetNewItemId("Channel " + channel.Name, typeof(Channel));
        var movies = await CollectionAsync(user, "movies", "Filmes", CollectionTypeOptions.movies, ct);
        var shows = await CollectionAsync(user, "series", "Séries", CollectionTypeOptions.tvshows, ct);

        // Native Live TV is a global catalogue. Block every other permanently
        // reserved slot using native inherited-tag permissions, including slots
        // which have not yet been allocated. No account-to-account race exists.
        ApplyIsolationPolicy(user, slot);
        user.SetPreference(PreferenceKind.EnabledFolders, new[] { movies.Collection.Id, shows.Collection.Id });
        await _users.UpdateUserAsync(user).ConfigureAwait(false);

        var root = await channel.GetChannelItems(new InternalChannelItemQuery { UserId = owner }, ct);
        var count = 0;
        var enrichment = new List<BaseItem>();
        foreach (var group in root.Items)
        {
            ct.ThrowIfCancellationRequested();
            if (!channel.OwnsActiveSnapshot(owner))
                throw new IOException("Native catalogue session changed.");
            var categories = await channel.GetChannelItems(new InternalChannelItemQuery
                { UserId = owner, FolderId = group.Id }, ct);
            foreach (var category in categories.Items)
            {
                var entries = await channel.GetChannelItems(new InternalChannelItemQuery
                    { UserId = owner, FolderId = category.Id }, ct);
                foreach (var entry in entries.Items)
                {
                    ct.ThrowIfCancellationRequested();
                    if (++count > 50000)
                        throw new IOException("Native catalogue budget exceeded.");
                    if (entry.IsLiveStream)
                    {
                        var external = CanonicalExternalId(entry.Id);
                        var id = _library.GetNewItemId((TvServiceName + external + "4").ToLowerInvariant(), typeof(LiveTvChannel));
                        var parent = _liveTv.GetInternalLiveTvFolder(ct);
                        var live = new LiveTvChannel
                        {
                            Id = id, Name = entry.Name, ExternalId = external,
                            ChannelId = sourceId, ServiceName = TvServiceName,
                            ChannelType = ChannelType.TV,
                            // Nonempty opaque path bypasses the unrelated native
                            // tuner source provider. The private provider below
                            // supplies the only usable source during negotiation.
                            Path = "vivoapk-native:" + id.ToString("N"),
                            Number = count.ToString(System.Globalization.CultureInfo.InvariantCulture),
                            Tags = new[] { Marker, SlotTag(slot) }, Genres = new[] { category.Name },
                        };
                        await SaveAsync(live, parent, ct);
                        enrichment.Add(live);
                    }
                    else if (entry.ContentType == ChannelMediaContentType.Movie)
                    {
                        var movie = NativeItem<Movie>(entry, slot, sourceId);
                        movie.Genres = new[] { category.Name };
                        await SaveAsync(movie, movies.Physical, ct);
                        enrichment.Add(movie);
                    }
                    else if (entry.FolderType == ChannelFolderType.Series)
                    {
                        var series = NativeItem<Series>(entry, slot, sourceId);
                        // Native clients exclude virtual (pathless) shows.
                        // Real metadata-only directories also give the normal
                        // library scanner stable identities without STRM/media
                        // files, upstream URLs or credentials on disk.
                        series.Path = Path.Combine(shows.Physical.Path, series.Id.ToString("N"));
                        EnsureManagedDirectory(series.Path);
                        series.Id = _library.GetNewItemId(series.Path, typeof(Series));
                        series.Genres = new[] { category.Name };
                        await SaveAsync(series, shows.Physical, ct);
                        enrichment.Add(series);
                        var seasons = await channel.GetChannelItems(new InternalChannelItemQuery
                            { UserId = owner, FolderId = entry.Id }, ct);
                        foreach (var seasonEntry in seasons.Items)
                        {
                            var season = NativeItem<Season>(seasonEntry, slot, sourceId);
                            season.Path = Path.Combine(series.Path, "Season " +
                                (season.IndexNumber?.ToString(System.Globalization.CultureInfo.InvariantCulture)
                                    ?? season.Id.ToString("N")));
                            EnsureManagedDirectory(season.Path);
                            season.Id = _library.GetNewItemId(season.Path, typeof(Season));
                            season.SeriesId = series.Id;
                            season.SeriesName = series.Name;
                            season.SeriesPresentationUniqueKey = series.PresentationUniqueKey;
                            await SaveAsync(season, series, ct);
                            var episodes = await channel.GetChannelItems(new InternalChannelItemQuery
                                { UserId = owner, FolderId = seasonEntry.Id }, ct);
                            foreach (var ep in episodes.Items)
                            {
                                if (++count > 50000) throw new IOException("Native catalogue budget exceeded.");
                                var episode = NativeItem<Episode>(ep, slot, sourceId);
                                episode.SeriesId = series.Id;
                                episode.SeriesName = series.Name;
                                episode.SeriesPresentationUniqueKey = series.PresentationUniqueKey;
                                episode.SeasonId = season.Id;
                                episode.SeasonName = season.Name;
                                await SaveAsync(episode, season, ct);
                            }
                        }
                    }
                }
            }
        }
        // Hide only the obsolete test tile, retaining the source-channel
        // permissions needed to authorize the real native playback entities.
        var excluded = user.GetPreferenceValues<Guid>(PreferenceKind.MyMediaExcludes)
            .Concat(user.GetPreferenceValues<Guid>(PreferenceKind.EnabledChannels)).Distinct().ToArray();
        user.SetPreference(PreferenceKind.MyMediaExcludes, excluded);
        await _users.UpdateUserAsync(user).ConfigureAwait(false);
        _logger.LogInformation("Native catalogue synchronization completed ({Count} entries).", count);
        // Enrichment never delays first native catalogue visibility. Missing
        // provider artwork/EPG is not replaced with fabricated station metadata.
        var artRoot = Path.Combine(_paths.DataPath, "vivoapk-native-artwork", owner.ToString("N"));
        EnsureManagedDirectory(artRoot);
        long bytesUsed = Directory.EnumerateFiles(artRoot).Sum(p => new FileInfo(p).Length);
        var requests = 0;
        foreach (var item in enrichment)
        {
            ct.ThrowIfCancellationRequested();
            if (!channel.OwnsActiveSnapshot(owner)) break;
            if (item is LiveTvChannel live)
            {
                var programmes = await channel.NativeProgrammesAsync(owner, item.ExternalId, ct);
                foreach (var programme in programmes)
                {
                    var external = "vivoapk-programme:" + item.ExternalId + ":" + programme.Start.Ticks;
                    await SaveAsync(new LiveTvProgram
                    {
                        Id = _library.GetNewItemId(("Emby" + external + "4").ToLowerInvariant(), typeof(LiveTvProgram)),
                        ExternalId = external, Name = programme.Title, StartDate = programme.Start,
                        EndDate = programme.End, ChannelId = live.Id, ServiceName = TvServiceName,
                        Tags = new[] { Marker, SlotTag(slot) },
                    }, live, ct);
                }
            }
            if (item.HasImage(ImageType.Primary) || bytesUsed >= 128L * 1024 * 1024 || requests++ >= 64)
                continue;
            var image = await channel.NativeArtworkAsync(owner, item.ExternalId, ct);
            var extension = image is null ? null : ImageExtension(image);
            if (image is null || extension is null || image.Length > 2 * 1024 * 1024 ||
                bytesUsed + image.Length > 128L * 1024 * 1024)
                continue;
            var path = Path.Combine(artRoot, item.Id.ToString("N") + extension);
            if (File.Exists(path) && (File.GetAttributes(path) & FileAttributes.ReparsePoint) != 0)
                throw new IOException("Linked artwork file refused.");
            await File.WriteAllBytesAsync(path, image, ct);
            bytesUsed += image.Length;
            item.SetImagePath(ImageType.Primary, path);
            await _library.UpdateItemAsync(item, item.GetParent(), ItemUpdateType.ImageUpdate, ct);
        }
    }

    private static string? ImageExtension(byte[] image) => image.AsSpan().StartsWith(new byte[] { 137, 80, 78, 71, 13, 10, 26, 10 })
        ? ".png" : image.AsSpan().StartsWith(new byte[] { 255, 216, 255 }) ? ".jpg"
        : image.Length >= 12 && System.Text.Encoding.ASCII.GetString(image, 0, 4) == "RIFF" &&
            System.Text.Encoding.ASCII.GetString(image, 8, 4) == "WEBP" ? ".webp" : null;

    private T NativeItem<T>(ChannelItemInfo info, int slot, Guid sourceId) where T : BaseItem, new()
    {
        var external = CanonicalExternalId(info.Id);
        var item = new T
        {
            Id = _library.GetNewItemId("vivoapk-native-v1:" + external, typeof(T)),
            ExternalId = external, ChannelId = sourceId, Name = info.Name,
            IndexNumber = info.IndexNumber, ParentIndexNumber = info.ParentIndexNumber,
            Overview = info.Overview, ProductionYear = info.ProductionYear,
            RunTimeTicks = info.RunTimeTicks, Tags = new[] { Marker, SlotTag(slot) },
            IsLocked = true,
        };
        // Native Series/Season navigation must use the indexed hierarchy.
        // A ChannelId on a Folder makes Jellyfin call ChannelManager instead.
        if (item.IsFolder)
            item.ChannelId = Guid.Empty;
        return item;
    }

    private async Task SaveAsync(BaseItem item, BaseItem parent, CancellationToken ct)
    {
        item.ParentId = parent.Id;
        // Jellyfin groups native queries by the stored presentation key.
        // The low-level CreateItem API does not populate it automatically.
        item.PresentationUniqueKey = item.Id.ToString("N");
        var existing = _library.GetItemById(item.Id);
        var existingGuide = existing is LiveTvProgram && item is LiveTvProgram &&
            existing.ParentId == parent.Id && IsManaged(parent);
        if (existing is not null && ((!IsManaged(existing) && !existingGuide) || existing.GetType() != item.GetType()))
            throw new IOException("Native catalogue identity collision.");
        item.DateCreated = existing?.DateCreated ?? DateTime.UtcNow;
        item.ImageInfos = existing?.ImageInfos ?? item.ImageInfos;
        item.DateModified = DateTime.UtcNow;
        if (existing is null)
            _library.CreateItem(item, parent);
        else
            await _library.UpdateItemAsync(item, parent, ItemUpdateType.MetadataImport, ct).ConfigureAwait(false);
    }

    private async Task<(CollectionFolder Collection, Folder Physical)> CollectionAsync(
        User user, string key, string title, CollectionTypeOptions type, CancellationToken ct)
    {
        var root = Path.Combine(_paths.DataPath, "vivoapk-native", user.Id.ToString("N"), key);
        EnsureManagedDirectory(root);
        var folders = _library.GetVirtualFolders().Where(v => v.Locations.Length == 1 &&
            string.Equals(v.Locations[0], root, StringComparison.Ordinal)).ToArray();
        if (folders.Length == 0)
        {
            await _library.AddVirtualFolder("VivoAPK-native-" + user.Id.ToString("N") + "-" + key,
                type, new LibraryOptions { PathInfos = new[] { new MediaPathInfo(root) },
                    EnableRealtimeMonitor = false, SaveLocalMetadata = false }, refreshLibrary: false);
            folders = _library.GetVirtualFolders().Where(v => v.Locations.Length == 1 &&
                string.Equals(v.Locations[0], root, StringComparison.Ordinal)).ToArray();
        }
        if (folders.Length != 1 || !Guid.TryParse(folders[0].ItemId, out var id) ||
            _library.GetItemById(id) is not CollectionFolder collection)
            throw new IOException("Native collection unavailable.");
        var physical = _library.FindByPath(root, true) as Folder;
        if (physical is null)
        {
            physical = new Folder { Id = _library.GetNewItemId(root, typeof(Folder)), Path = root,
                Name = title, ParentId = _library.RootFolder.Id, IsLocked = true };
            physical.PresentationUniqueKey = physical.Id.ToString("N");
            _library.CreateItem(physical, _library.RootFolder);
        }
        collection.Name = title;
        collection.PresentationUniqueKey = collection.Id.ToString("N");
        collection.IsLocked = true;
        collection.PhysicalLocationsList = new[] { root };
        collection.PhysicalFolderIds = new[] { physical.Id };
        await _library.UpdateItemAsync(collection, _library.GetUserRootFolder(),
            ItemUpdateType.MetadataEdit, ct);
        return (collection, physical);
    }

    private void EnsureManagedDirectory(string directory)
    {
        var boundary = Path.GetFullPath(_paths.DataPath).TrimEnd(Path.DirectorySeparatorChar);
        var full = Path.GetFullPath(directory);
        if (!full.StartsWith(boundary + Path.DirectorySeparatorChar, StringComparison.Ordinal))
            throw new IOException("Native catalogue directory escaped project data.");
        void CheckLinks()
        {
            for (var path = new DirectoryInfo(full); path is not null &&
                path.FullName != boundary; path = path.Parent)
                if ((Directory.Exists(path.FullName) || File.Exists(path.FullName)) &&
                    (File.GetAttributes(path.FullName) & FileAttributes.ReparsePoint) != 0)
                    throw new IOException("Linked native catalogue directory refused.");
        }
        CheckLinks();
        Directory.CreateDirectory(full);
        CheckLinks();
    }
}
