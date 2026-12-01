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
using MediaBrowser.Controller.Persistence;
using MediaBrowser.Controller.Providers;
using MediaBrowser.Model.IO;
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
    private readonly IItemPersistenceService _persistence;
    private readonly IProviderManager _providers;
    private readonly IFileSystem _fileSystem;
    private readonly IUserManager _users;
    private readonly IApplicationPaths _paths;
    private readonly ILiveTvManager _liveTv;
    private readonly IChannelManager _channelManager;
    private readonly VivoapkLivePreviewChannel[] _channels;
    private readonly ILogger<VivoapkNativePresentation> _logger;
    private readonly System.Threading.Channels.Channel<Guid> _queue =
        System.Threading.Channels.Channel.CreateBounded<Guid>(64);
    private readonly ConcurrentDictionary<Guid, byte> _pending = new();
    private readonly ConcurrentDictionary<Guid, byte> _owners = new();
    // Only the single queue consumer touches cursors. They contain metadata,
    // never credentials. A restart starts a new idempotent traversal on login.
    private readonly Dictionary<Guid, SyncCursor> _cursors = new();
    // Native show navigation and the background catalogue use the same
    // materializer. Bounded striped locks serialize updates to a series
    // without holding the entire catalogue while a provider request runs.
    private readonly SemaphoreSlim[] _seriesLocks =
        Enumerable.Range(0, 64).Select(_ => new SemaphoreSlim(1, 1)).ToArray();
    private const string HierarchyMarker = "VivoapkNativeHierarchyUtc";
    private const long FreeSpaceReserve = 8L * 1024 * 1024 * 1024;
    private sealed class SyncCursor(string snapshotKey, Guid movies, Guid shows)
    {
        public string SnapshotKey = snapshotKey;
        public Guid Movies = movies;
        public Guid Shows = shows;
        public Queue<string> Work = new();
        public bool SafeToReconcile = true;
        public Queue<Guid> SeriesWork = new();
        public DateTime StartedAt = DateTime.UtcNow;
        // One existing metadata traversal handles guide, details and the
        // source's primary images. No separate image worker or catalogue.
        public Queue<Guid> Enrichment = new();
        public Queue<Guid> PriorityEnrichment = new();
        // Membership only for the existing work queues. Partial, successfully
        // persisted batches may advance metadata without authorizing removal.
        public HashSet<Guid> QueuedEnrichment = new();
        public HashSet<Guid> QueuedSeries = new();
        public bool EnrichmentTurn;
        public bool HasEnrichment => SeriesWork.Count > 0 || Enrichment.Count > 0
            || PriorityEnrichment.Count > 0;
        public bool RunPrimary => Work.Count > 0 && (!EnrichmentTurn || !HasEnrichment);
        private bool _preferPriority = true;
        public Queue<Guid> NextEnrichmentQueue()
        {
            _preferPriority = !_preferPriority;
            return PriorityEnrichment.Count > 0 && (_preferPriority || Enrichment.Count == 0)
                ? PriorityEnrichment : Enrichment;
        }
        public HashSet<Guid> Seen = new();
        public Queue<Guid>? Stale;
        public DateTime CompletedAt;
    }

    public VivoapkNativePresentation(ILibraryManager library, IUserManager users,
        IApplicationPaths paths, ILiveTvManager liveTv, IChannelManager channelManager, IEnumerable<IChannel> channels,
        ILogger<VivoapkNativePresentation> logger, IItemPersistenceService persistence,
        IProviderManager providers, IFileSystem fileSystem)
    {
        _library = library;
        _persistence = persistence;
        _providers = providers;
        _fileSystem = fileSystem;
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
        if (!Enabled) return;
        _owners.TryAdd(owner, 0);
        if (!_pending.TryAdd(owner, 0)) return;
        if (!_queue.Writer.TryWrite(owner))
            _pending.TryRemove(owner, out _);
    }

    protected override Task ExecuteAsync(CancellationToken stoppingToken)
        => Task.WhenAll(ConsumeAsync(stoppingToken), ScheduleAsync(stoppingToken));

    private async Task ScheduleAsync(CancellationToken ct)
    {
        using var timer = new PeriodicTimer(TimeSpan.FromSeconds(20));
        while (await timer.WaitForNextTickAsync(ct))
            foreach (var owner in _owners.Keys) Enqueue(owner);
    }

    private async Task ConsumeAsync(CancellationToken stoppingToken)
    {
        await foreach (var owner in _queue.Reader.ReadAllAsync(stoppingToken))
        {
            var progressed = false;
            try
            {
                using var deadline = CancellationTokenSource.CreateLinkedTokenSource(stoppingToken);
                // The existing queue runs one root at a time. Give the
                // streamed primary list its bounded transfer/write budget,
                // but retain the shorter enrichment budget.
                deadline.CancelAfter(!_cursors.TryGetValue(owner, out var current)
                    || current.RunPrimary || current.CompletedAt != default
                    ? TimeSpan.FromMinutes(5) : TimeSpan.FromMinutes(2));
                await SynchronizeAsync(owner, deadline.Token).ConfigureAwait(false);
                progressed = true;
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
            // Yield ownership between bounded passes so one large catalogue
            // cannot starve another subscriber. Failed passes retry on timer.
            if (progressed && _cursors.TryGetValue(owner, out var cursor) && cursor.CompletedAt == default)
                Enqueue(owner);
        }
    }

    internal async Task SynchronizeAsync(Guid owner, CancellationToken ct)
    {
        if (!Enabled)
            return;
        var user = _users.GetUserById(owner);
        var channel = _channels.FirstOrDefault(c => c.OwnsActiveSnapshot(owner));
        if (user is null || channel is null || user.HasPermission(PermissionKind.IsAdministrator)
            || user.HasPermission(PermissionKind.IsDisabled)
            || user.AuthenticationProviderId != typeof(MegaAuthenticationProvider).FullName)
        {
            _cursors.Remove(owner);
            _owners.TryRemove(owner, out _);
            return;
        }
        var slot = channel.NativeSlot;
        var sourceId = _library.GetNewItemId("Channel " + channel.Name, typeof(Channel));
        var key = channel.GetCacheKey(owner.ToString("N"));
        if (!_cursors.TryGetValue(owner, out var cursor) || cursor.SnapshotKey != key ||
            (cursor.CompletedAt != default && DateTime.UtcNow - cursor.CompletedAt >= TimeSpan.FromHours(6)))
        {
            var movies = await CollectionAsync(user, "movies", "Filmes", CollectionTypeOptions.movies, ct);
            var shows = await CollectionAsync(user, "series", "Séries", CollectionTypeOptions.tvshows, ct);
            ApplyIsolationPolicy(user, slot);
            user.SetPreference(PreferenceKind.EnabledFolders, new[] { movies.Collection.Id, shows.Collection.Id });
            // Hide only the obsolete test tile; preserve playback permissions.
            var excluded = user.GetPreferenceValues<Guid>(PreferenceKind.MyMediaExcludes)
                .Concat(user.GetPreferenceValues<Guid>(PreferenceKind.EnabledChannels)).Distinct().ToArray();
            user.SetPreference(PreferenceKind.MyMediaExcludes, excluded);
            await _users.UpdateUserAsync(user).ConfigureAwait(false);
            cursor = new SyncCursor(key, movies.Physical.Id, shows.Physical.Id);
            cursor.Work.Enqueue("live");
            cursor.Work.Enqueue("vod");
            cursor.Work.Enqueue("series");
            _cursors[owner] = cursor;
        }
        if (cursor.CompletedAt != default) return;
        if (cursor.RunPrimary)
        {
            // Even a timed-out root leaves a turn for previously saved
            // authorized rows. Do not make guide/images depend on all roots.
            cursor.EnrichmentTurn = true;
            var root = cursor.Work.Peek();
            var rootSeen = new HashSet<Guid>();
            var batch = new List<(BaseItem Item, BaseItem Parent)>(64);
            var liveNumber = 0;
            void CheckSnapshot()
            {
                ct.ThrowIfCancellationRequested();
                if (!channel.OwnsActiveSnapshot(owner) || channel.GetCacheKey(owner.ToString("N")) != key)
                    throw new IOException("Native catalogue session changed.");
            }
            async Task FlushAsync()
            {
                if (batch.Count == 0) return;
                CheckSnapshot();
                // Preserve the existing native batch write and owner locks.
                await SaveCatalogueBatchAsync(batch, ct).ConfigureAwait(false);
                foreach (var (item, _) in batch)
                {
                    var saved = _library.GetItemById(item.Id) ?? item;
                    if (!IsManaged(saved) || !saved.Tags.Contains(SlotTag(slot), StringComparer.Ordinal))
                        continue;
                    if ((saved is LiveTvChannel || saved is Series &&
                        (IsPendingArtwork(saved) || NeedsDetails(saved))) && cursor.QueuedEnrichment.Add(saved.Id))
                        cursor.PriorityEnrichment.Enqueue(saved.Id);
                    else if (saved is Movie && (IsPendingArtwork(saved) || NeedsDetails(saved))
                        && cursor.QueuedEnrichment.Add(saved.Id))
                        cursor.Enrichment.Enqueue(saved.Id);
                    if (saved is Series && cursor.QueuedSeries.Add(saved.Id))
                        cursor.SeriesWork.Enqueue(saved.Id);
                }
                batch.Clear();
            }
            // One provider list for this root, streamed straight into native
            // batches. Retain only IDs and the existing enrichment work.
            long rejected;
            try
            {
                rejected = await channel.NativeCatalogueAsync(owner, root, async (entry, genre) =>
                {
                    CheckSnapshot();
                    BaseItem item;
                    BaseItem? parent;
                    if (entry.IsLiveStream)
                    {
                        var external = CanonicalExternalId(entry.Id);
                        var id = _library.GetNewItemId((TvServiceName + external + "4").ToLowerInvariant(), typeof(LiveTvChannel));
                        if (!rootSeen.Add(id)) return;
                        parent = _liveTv.GetInternalLiveTvFolder(ct);
                        item = new LiveTvChannel
                        {
                            Id = id, Name = entry.Name, ExternalId = external,
                            ChannelId = sourceId, ServiceName = TvServiceName, ChannelType = ChannelType.TV,
                            Path = "vivoapk-native:" + id.ToString("N"),
                            Number = (++liveNumber).ToString(System.Globalization.CultureInfo.InvariantCulture),
                            Tags = new[] { Marker, SlotTag(slot) }, Genres = new[] { genre },
                            ProviderIds = entry.ProviderIds,
                        };
                    }
                    else if (entry.ContentType == ChannelMediaContentType.Movie)
                    {
                        var movie = NativeItem<Movie>(entry, slot, sourceId);
                        movie.Genres = new[] { genre };
                        item = movie;
                        parent = _library.GetItemById(cursor.Movies);
                        if (!rootSeen.Add(item.Id)) return;
                    }
                    else if (entry.FolderType == ChannelFolderType.Series)
                    {
                        var series = NativeItem<Series>(entry, slot, sourceId);
                        parent = _library.GetItemById(cursor.Shows);
                        if (parent is null) throw new IOException("Native parent unavailable.");
                        series.Path = Path.Combine(parent.Path, series.Id.ToString("N"));
                        EnsureManagedDirectory(series.Path);
                        series.Id = _library.GetNewItemId(series.Path, typeof(Series));
                        series.Genres = new[] { genre };
                        item = series;
                        if (!rootSeen.Add(item.Id)) return;
                    }
                    else throw new IOException("Unexpected native catalogue item.");
                    if (parent is null) throw new IOException("Native parent unavailable.");
                    batch.Add((item, parent));
                    if (batch.Count == 64) await FlushAsync().ConfigureAwait(false);
                }, ct).ConfigureAwait(false);
                await FlushAsync().ConfigureAwait(false);
                CheckSnapshot();
            }
            catch
            {
                // A failed root must not prevent the other primary lists
                // from becoming available. Retain its retry work.
                if (cursor.Work.Count > 1) cursor.Work.Enqueue(cursor.Work.Dequeue());
                throw;
            }
            // The provider stream reached its explicit completion marker.
            // Failed roots leave their queue position unchanged and do not
            // contribute any IDs to destructive reconciliation.
            cursor.Seen.UnionWith(rootSeen);
            // An empty or partly unrepresentable root is not sufficient
            // evidence to delete formerly valid native records.
            cursor.SafeToReconcile &= rejected == 0 && rootSeen.Count > 0;
            cursor.Work.Dequeue();
            _logger.LogInformation("Native catalogue root {Root} indexed {Count} records; rejected {Rejected}.",
                root, rootSeen.Count, rejected);
            // Yield to the same existing enrichment queue on the next pass.
            // Reconciliation still needs a complete marker for every root.
            return;
        }
        cursor.EnrichmentTurn = false;

        // Fill native image storage alongside the existing metadata work.
        // Keep bounded passes; playback never waits for catalogue enrichment.
        var requests = 0;
        var enrichmentLimit = cursor.SeriesWork.Count > 0 || cursor.Work.Count > 0 ? 16 : 64;
        while ((cursor.PriorityEnrichment.Count > 0 || cursor.Enrichment.Count > 0)
            && requests++ < enrichmentLimit)
        {
            ct.ThrowIfCancellationRequested();
            if (!channel.OwnsActiveSnapshot(owner)) break;
            var queue = cursor.NextEnrichmentQueue();
            if (queue.Count == 0) break;
            var item = _library.GetItemById(queue.Peek());
            if (item is null) { queue.Dequeue(); continue; }
            var gate = HierarchyGate(item);
            if (gate is not null) await gate.WaitAsync(ct).ConfigureAwait(false);
            try
            {
                // Re-read after acquiring the hierarchy lock: an on-demand
                // import may have just updated this item.
                item = _library.GetItemById(queue.Peek());
                if (item is null || !IsManaged(item) || !item.Tags.Contains(SlotTag(slot), StringComparer.Ordinal))
                { queue.Dequeue(); continue; }
                if (IsPendingArtwork(item))
                {
                    await StorePendingArtworkAsync(owner, item.Id, ct).ConfigureAwait(false);
                    item = _library.GetItemById(item.Id);
                    if (item is null || !IsManaged(item) || !item.Tags.Contains(SlotTag(slot), StringComparer.Ordinal))
                    { queue.Dequeue(); continue; }
                }
                var detailVersion = DetailVersion();
                if (item is Movie or Series && NeedsDetails(item))
                {
                    var details = await channel.NativeDetailsAsync(owner, item.ExternalId, ct);
                    if (details is not null)
                    {
                        item.Overview = details.Overview ?? item.Overview;
                        item.ProductionYear = details.ProductionYear ?? item.ProductionYear;
                        item.RunTimeTicks = details.RuntimeTicks ?? item.RunTimeTicks;
                        item.ProviderIds["VivoapkNativeDetails"] = detailVersion;
                        await UpdateMetadataAsync(item, item.GetParent(), ct);
                    }
                }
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
                queue.Dequeue();
            }
            finally { gate?.Release(); }
        }
        const int hierarchyLimit = 4;
        for (var i = 0; i < hierarchyLimit
            && cursor.SeriesWork.TryPeek(out var seriesId); i++)
        {
            List<BaseItem> children;
            try
            {
                children = await PopulateSeriesAsync(owner, channel, seriesId, true, ct, returnExisting: true)
                    .ConfigureAwait(false);
            }
            catch
            {
                // Preserve unfinished work, but let the next bounded pass
                // advance other series instead of blocking behind one failure.
                cursor.SeriesWork.Enqueue(cursor.SeriesWork.Dequeue());
                throw;
            }
            cursor.SeriesWork.Dequeue();
            foreach (var child in children)
            {
                cursor.Seen.Add(child.Id);
                if (child is Episode && IsPendingArtwork(child) && cursor.QueuedEnrichment.Add(child.Id))
                    cursor.Enrichment.Enqueue(child.Id);
            }
        }

        if (cursor.CompletedAt != default) return;
        if (cursor.Work.Count == 0 && cursor.SeriesWork.Count == 0
            && cursor.Enrichment.Count == 0 && cursor.PriorityEnrichment.Count == 0)
        {
            if (!channel.OwnsActiveSnapshot(owner) || channel.GetCacheKey(owner.ToString("N")) != key)
                throw new IOException("Native catalogue session changed before reconciliation.");
            if (!cursor.SafeToReconcile)
            {
                cursor.Seen.Clear();
                cursor.Seen.TrimExcess();
                cursor.QueuedSeries.Clear(); cursor.QueuedSeries.TrimExcess();
                cursor.QueuedEnrichment.Clear(); cursor.QueuedEnrichment.TrimExcess();
                cursor.CompletedAt = DateTime.UtcNow;
                _logger.LogWarning("Native catalogue reconciliation withheld: empty or rejected root records.");
                return;
            }
            // Retire old metadata only after complete authorized primary
            // lists and enrichment. A failed transfer cannot authorize deletion.
            cursor.Stale ??= new Queue<Guid>(_library.GetItemList(new InternalItemsQuery
            {
                Tags = new[] { SlotTag(slot) }, Recursive = true,
                IncludeItemTypes = new[] { BaseItemKind.Movie, BaseItemKind.Series, BaseItemKind.Season,
                    BaseItemKind.Episode, BaseItemKind.LiveTvChannel, BaseItemKind.LiveTvProgram },
            }).Where(item => IsManaged(item) && item.Tags.Contains(SlotTag(slot), StringComparer.Ordinal)
                && (item is LiveTvProgram p ? p.EndDate <= DateTime.UtcNow || !cursor.Seen.Contains(p.ChannelId)
                    : !cursor.Seen.Contains(item.Id))
                // Native navigation may have refreshed a hierarchy after
                // the background snapshot began. Do not retire those rows.
                && (!(item is Series or Season or Episode) || item.DateModified < cursor.StartedAt))
                .OrderBy(item => item is LiveTvProgram ? 0 : item is Episode or Movie ? 1 : item is Season ? 2 : item is Series ? 3 : 4)
                .Select(item => item.Id));
            for (var removed = 0; cursor.Stale.Count > 0 && removed < 256; removed++)
            {
                ct.ThrowIfCancellationRequested();
                var staleId = cursor.Stale.Peek();
                var stale = _library.GetItemById(staleId);
                var gate = stale is null ? null : HierarchyGate(stale);
                if (gate is not null) await gate.WaitAsync(ct).ConfigureAwait(false);
                try
                {
                    stale = _library.GetItemById(staleId);
                    if (stale is not null && IsManaged(stale) && stale.Tags.Contains(SlotTag(slot), StringComparer.Ordinal))
                    {
                        if (stale is Series or Season or Episode && stale.DateModified >= cursor.StartedAt)
                        { cursor.Stale.Dequeue(); continue; }
                        var metadataDirectory = stale is Series or Season;
                        if (metadataDirectory)
                        {
                            var boundary = Path.Combine(_paths.DataPath, "vivoapk-native", owner.ToString("N"), "series") + Path.DirectorySeparatorChar;
                            if (!Path.GetFullPath(stale.Path).StartsWith(boundary, StringComparison.Ordinal))
                                throw new IOException("Native stale directory escaped owner metadata.");
                            EnsureManagedDirectory(stale.Path);
                            // Foreign/physical files are never a migration cleanup target.
                            if (Directory.EnumerateFileSystemEntries(stale.Path).Any())
                            { cursor.Stale.Dequeue(); continue; }
                        }
                        var children = _library.GetItemList(new InternalItemsQuery { ParentId = stale.Id, Recursive = true });
                        if (children.Any(child => !IsManaged(child) || cursor.Seen.Contains(child.Id) ||
                            !child.Tags.Contains(SlotTag(slot), StringComparer.Ordinal)
                            || child is Series or Season or Episode && child.DateModified >= cursor.StartedAt))
                        { cursor.Stale.Dequeue(); continue; }
                        _library.DeleteItem(stale, new DeleteOptions
                            { DeleteFileLocation = false, DeleteFromExternalProvider = false }, notifyParentItem: false);
                        if (metadataDirectory && !Directory.EnumerateFileSystemEntries(stale.Path).Any())
                            Directory.Delete(stale.Path);
                    }
                    cursor.Stale.Dequeue();
                }
                finally { gate?.Release(); }
            }
            if (cursor.Stale.Count > 0) return;
            cursor.Seen.Clear();
            cursor.Seen.TrimExcess();
            cursor.QueuedSeries.Clear(); cursor.QueuedSeries.TrimExcess();
            cursor.QueuedEnrichment.Clear(); cursor.QueuedEnrichment.TrimExcess();
            cursor.CompletedAt = DateTime.UtcNow;
            _logger.LogInformation("Native catalogue traversal and enrichment completed.");
        }
    }

    // Persist the authorized reference as provider metadata, not as a fake
    // remote ImageInfo. Stock background image refresh must never attempt a
    // DNS download of our locator. Existing legacy locators are recognized
    // until the normal native write or image request replaces them.
    internal bool IsPendingArtwork(BaseItem item)
        => IsManaged(item)
            && VivoapkArtworkReference.TryRead(item.ProviderIds, out _, out _)
            && (item.GetImageInfo(ImageType.Primary, 0) is not { } image
                || VivoapkArtworkReference.IsLocator(image.Path, item.Id));

    internal bool HasPendingArtwork(Guid itemId)
        => _library.GetItemById(itemId) is { } item && IsPendingArtwork(item);

    private (Guid Owner, string Snapshot)? ArtworkOwner(Guid itemId)
    {
        if (!Enabled || _library.GetItemById(itemId) is not { } item || !IsManaged(item))
            return null;
        var reservations = Plugin.Instance?.Configuration.ChannelSlotOwners;
        if (reservations is null || reservations.Length != VivoapkLivePreviewChannel.MaxChannels)
            return null;
        var slots = Enumerable.Range(0, reservations.Length)
            .Where(slot => item.Tags.Contains(SlotTag(slot), StringComparer.Ordinal)).Take(2).ToArray();
        if (slots.Length != 1 || !Guid.TryParse(reservations[slots[0]], out var owner)
            || owner == Guid.Empty) return null;
        var user = _users.GetUserById(owner);
        if (user is null || user.AuthenticationProviderId != typeof(MegaAuthenticationProvider).FullName
            || user.HasPermission(PermissionKind.IsDisabled) || user.HasPermission(PermissionKind.IsAdministrator)
            || _library.GetItemById<BaseItem>(itemId, user) is not { } visible
            || !visible.IsVisible(user)) return null;
        // Pending remote locators require the exact provider DNS family.
        // Existing local images remain subject to the same owner check.
        bool pending = IsPendingArtwork(item);
        bool hasRef = VivoapkArtworkReference.TryRead(item.ProviderIds, out _, out var platform);
        if (pending && !hasRef) return null;
        var channel = _channels.FirstOrDefault(c => c.NativeSlot == slots[0]
            && c.OwnsActiveSnapshot(owner)
            && (!hasRef || c.NativeSmartTv == VivoapkLivePreviewChannel.IsSmartTv(platform)));
        if (channel is null) return null;
        return (owner, channel.GetCacheKey(owner.ToString("N")));
    }

    internal string? ArtworkTag(Guid owner, Guid itemId)
    {
        var scope = ArtworkOwner(itemId);
        return scope is { } current && owner == current.Owner
            ? VivoapkArtworkReference.AccessTag(owner, itemId, current.Snapshot) : null;
    }

    internal Guid AdmitArtwork(Guid authenticatedOwner, Guid itemId, string? tag, bool anonymous)
    {
        var scope = ArtworkOwner(itemId);
        if (scope is not { } current) return Guid.Empty;
        if (authenticatedOwner == current.Owner) return current.Owner;
        return anonymous && authenticatedOwner == Guid.Empty
            && VivoapkArtworkReference.MatchesTag(tag, current.Owner, itemId, current.Snapshot)
            ? current.Owner : Guid.Empty;
    }

    internal async Task<byte[]?> ResolveArtworkAsync(Guid owner, Guid itemId, CancellationToken ct)
    {
        if (!Enabled || _library.GetItemById(itemId) is not { } item || !IsPendingArtwork(item)
            || !VivoapkArtworkReference.TryRead(item.ProviderIds, out var reference, out var platform))
            return null;
        var channel = _channels.FirstOrDefault(c => c.NativeSmartTv == VivoapkLivePreviewChannel.IsSmartTv(platform)
            && c.OwnsActiveSnapshot(owner) && item.Tags.Contains(SlotTag(c.NativeSlot), StringComparer.Ordinal));
        if (channel is null || AdmitArtwork(owner, itemId, null, false) != owner
            || new DriveInfo(Path.GetPathRoot(_paths.DataPath)!).AvailableFreeSpace < FreeSpaceReserve + 2 * 1024 * 1024)
            return null;
        // Resolve only the saved, account-bound image through the already
        // authorized private Unix socket. Never fetch a caller-supplied URL.
        using var deadline = CancellationTokenSource.CreateLinkedTokenSource(ct);
        deadline.CancelAfter(TimeSpan.FromSeconds(15));
        var bytes = await channel.NativeArtworkAsync(owner, item.ExternalId, reference, platform,
            deadline.Token).ConfigureAwait(false);
        if (_library.GetItemById(itemId) is not { } current || !IsPendingArtwork(current)
            || !VivoapkArtworkReference.TryRead(current.ProviderIds, out var active, out var family)
            || active != reference || family != platform || AdmitArtwork(owner, itemId, null, false) != owner)
            return null;
        return bytes;
    }

    // The existing striped gate also protects movie/channel image updates.
    // The original controller reads a local native image after this operation.
    // No remote URL, image bytes or subscriber credential are exposed.
    internal async Task<bool> EnsureArtworkAsync(Guid owner, Guid itemId, CancellationToken ct)
    {
        if (_library.GetItemById(itemId) is not { } item || !IsManaged(item))
            return false;
        var gate = HierarchyGate(item);
        if (gate is not null) await gate.WaitAsync(ct).ConfigureAwait(false);
        try { return await StorePendingArtworkAsync(owner, itemId, ct).ConfigureAwait(false); }
        finally { gate?.Release(); }
    }

    // Caller holds the item/hierarchy gate. Resolve only the saved,
    // authorized reference; use Jellyfin's own image saver and image index.
    private async Task<bool> StorePendingArtworkAsync(Guid owner, Guid itemId, CancellationToken ct)
    {
        try
        {
            if (_library.GetItemById(itemId) is not { } item || !IsManaged(item)
                || AdmitArtwork(owner, itemId, null, false) != owner || owner == Guid.Empty)
                return false;
            if (!IsPendingArtwork(item))
                return item.HasImage(ImageType.Primary);
            var bytes = await ResolveArtworkAsync(owner, itemId, ct).ConfigureAwait(false);
            if (bytes is null || bytes.Length == 0 || bytes.Length > 2 * 1024 * 1024)
                return false;
            var mime = bytes.AsSpan().StartsWith(new byte[] { 137, 80, 78, 71, 13, 10, 26, 10 }) ? "image/png"
                : bytes.AsSpan().StartsWith(new byte[] { 255, 216, 255 }) ? "image/jpeg"
                : bytes.Length >= 12 && bytes.AsSpan(0, 4).SequenceEqual("RIFF"u8)
                    && bytes.AsSpan(8, 4).SequenceEqual("WEBP"u8) ? "image/webp" : null;
            if (mime is null || _library.GetItemById(itemId) is not { } current
                || !IsPendingArtwork(current) || AdmitArtwork(owner, itemId, null, false) != owner
                || new DriveInfo(Path.GetPathRoot(_paths.DataPath)!).AvailableFreeSpace < FreeSpaceReserve + bytes.Length)
                return false;
            using var stream = new MemoryStream(bytes, writable: false);
            await _providers.SaveImage(current, stream, mime, ImageType.Primary, 0, ct).ConfigureAwait(false);
            if (current.GetImageInfo(ImageType.Primary, 0) is not { IsLocalFile: true }
                || IsPendingArtwork(current))
                return false;
            await _persistence.SaveImagesAsync(current, ct).ConfigureAwait(false);
            _library.RegisterItem(current);
            return true;
        }
        catch (OperationCanceledException) when (!ct.IsCancellationRequested)
        {
            _logger.LogWarning("Native artwork retrieval reached its time budget.");
            return false;
        }
        catch (Exception ex) when (ex is not OperationCanceledException)
        {
            _logger.LogWarning("Native artwork unavailable ({FailureType}); existing metadata preserved.", ex.GetType().Name);
            return false;
        }
    }

    // Triggered by the original Jellyfin Shows/Items actions. Hydrate only
    // the requested authorized series, not the entire supplier library.
    // The native controller still constructs the response and applies its
    // ordinary visibility, paging and sort rules.
    internal async Task EnsureSeriesAsync(Guid owner, Guid itemId, CancellationToken ct)
    {
        if (!Enabled || owner == Guid.Empty || itemId == Guid.Empty) return;
        var user = _users.GetUserById(owner);
        if (user is null || user.AuthenticationProviderId != typeof(MegaAuthenticationProvider).FullName
            || user.HasPermission(PermissionKind.IsAdministrator) || user.HasPermission(PermissionKind.IsDisabled))
            return;
        var item = _library.GetItemById<BaseItem>(itemId, user);
        if (item is null || !IsManaged(item)) return;
        var series = item as Series ?? (item is Season season
            ? _library.GetItemById<Series>(season.SeriesId, user) : null);
        if (series is null || !IsManaged(series)) return;
        var channel = _channels.FirstOrDefault(c => c.OwnsActiveSnapshot(owner)
            && series.Tags.Contains(SlotTag(c.NativeSlot), StringComparer.Ordinal)
            && item.Tags.Contains(SlotTag(c.NativeSlot), StringComparer.Ordinal));
        if (channel is null) return;
        using var deadline = CancellationTokenSource.CreateLinkedTokenSource(ct);
        deadline.CancelAfter(TimeSpan.FromSeconds(20));
        try
        {
            await PopulateSeriesAsync(owner, channel, series.Id, true, deadline.Token).ConfigureAwait(false);
        }
        catch (OperationCanceledException) when (!ct.IsCancellationRequested)
        {
            _logger.LogWarning("Native requested series hydration reached its time budget.");
        }
        catch (Exception ex) when (ex is not OperationCanceledException)
        {
            // Preserve the existing index on an upstream failure. Never
            // expose provider URLs, credentials or arbitrary exception text.
            _logger.LogWarning("Native requested series unavailable ({FailureType}); existing index preserved.", ex.GetType().Name);
        }
    }

    private SemaphoreSlim SeriesGate(Guid seriesId) => _seriesLocks[seriesId.GetHashCode() & 63];

    private SemaphoreSlim? HierarchyGate(BaseItem item) => item switch
    {
        Series series => SeriesGate(series.Id),
        Season season => SeriesGate(season.SeriesId),
        Episode episode => SeriesGate(episode.SeriesId),
        _ => SeriesGate(item.Id)
    };

    private async Task<List<BaseItem>> PopulateSeriesAsync(Guid owner, VivoapkLivePreviewChannel channel,
        Guid seriesId, bool allowFresh, CancellationToken ct, bool returnExisting = false)
    {
        var gate = SeriesGate(seriesId);
        await gate.WaitAsync(ct).ConfigureAwait(false);
        try
        {
            var key = channel.GetCacheKey(owner.ToString("N"));
            void CheckSnapshot()
            {
                ct.ThrowIfCancellationRequested();
                if (!channel.OwnsActiveSnapshot(owner) || channel.GetCacheKey(owner.ToString("N")) != key)
                    throw new IOException("Native catalogue session changed.");
            }
            CheckSnapshot();
            if (_library.GetItemById(seriesId) is not Series series || !IsManaged(series)
                || !series.Tags.Contains(SlotTag(channel.NativeSlot), StringComparer.Ordinal))
                throw new IOException("Native series unavailable.");
            var now = DateTime.UtcNow.Ticks;
            if (allowFresh && series.ProviderIds.TryGetValue(HierarchyMarker, out var saved)
                && long.TryParse(saved, out var ticks) && ticks > 0 && ticks <= now
                && now - ticks < TimeSpan.FromHours(6).Ticks)
            {
                if (!returnExisting) return new List<BaseItem>();
                // A successfully imported hierarchy is already native data.
                // Include its owned children in reconciliation rather than
                // downloading the same show again or treating it as absent.
                var indexedChildren = _library.GetItemList(new InternalItemsQuery
                {
                    ParentId = series.Id, Recursive = true,
                    IncludeItemTypes = new[] { BaseItemKind.Season, BaseItemKind.Episode },
                }).Where(x => IsManaged(x) && x.Tags.Contains(SlotTag(channel.NativeSlot), StringComparer.Ordinal)
                    && (x is Season season && season.SeriesId == series.Id ||
                        x is Episode episode && episode.SeriesId == series.Id)).ToList();
                CheckSnapshot();
                return indexedChildren;
            }
            var sourceId = _library.GetNewItemId("Channel " + channel.Name, typeof(Channel));
            var slot = channel.NativeSlot;
            var hierarchy = await channel.NativeSeriesHierarchyAsync(owner, series.ExternalId, ct)
                .ConfigureAwait(false);
            CheckSnapshot();
            var children = new List<BaseItem>();
            foreach (var (seasonInfo, episodes) in hierarchy)
            {
                CheckSnapshot();
                var season = NativeItem<Season>(seasonInfo, slot, sourceId);
                season.Path = Path.Combine(series.Path, "Season " +
                    (season.IndexNumber?.ToString(System.Globalization.CultureInfo.InvariantCulture) ?? season.Id.ToString("N")));
                EnsureManagedDirectory(season.Path);
                season.Id = _library.GetNewItemId(season.Path, typeof(Season));
                season.SeriesId = series.Id;
                season.SeriesName = series.Name;
                season.SeriesPresentationUniqueKey = series.PresentationUniqueKey;
                await SaveAsync(season, series, ct).ConfigureAwait(false);
                children.Add(season);
                foreach (var entry in episodes)
                {
                    CheckSnapshot();
                    var episode = NativeItem<Episode>(entry, slot, sourceId);
                    episode.SeriesId = series.Id;
                    episode.SeriesName = series.Name;
                    episode.SeriesPresentationUniqueKey = series.PresentationUniqueKey;
                    episode.SeasonId = season.Id;
                    episode.SeasonName = season.Name;
                    await SaveAsync(episode, season, ct).ConfigureAwait(false);
                    children.Add(episode);
                }
            }
            CheckSnapshot();
            series.ProviderIds[HierarchyMarker] = DateTime.UtcNow.Ticks.ToString(System.Globalization.CultureInfo.InvariantCulture);
            await UpdateMetadataAsync(series, series.GetParent(), ct).ConfigureAwait(false);
            return children;
        }
        finally { gate.Release(); }
    }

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
            ProviderIds = info.ProviderIds,
            IsLocked = true,
        };
        // Native Series/Season navigation must use the indexed hierarchy.
        // A ChannelId on a Folder makes Jellyfin call ChannelManager instead.
        if (item.IsFolder)
            item.ChannelId = Guid.Empty;
        return item;
    }

    private static string DetailVersion() =>
        DateTime.UtcNow.ToString("yyyyMMdd", System.Globalization.CultureInfo.InvariantCulture);

    private static bool NeedsDetails(BaseItem item) =>
        (string.IsNullOrWhiteSpace(item.Overview) || item.ProductionYear is null
            || item is Movie && item.RunTimeTicks is null)
        && (!item.ProviderIds.TryGetValue("VivoapkNativeDetails", out var version)
            || !version.StartsWith(DetailVersion(), StringComparison.Ordinal));

    private sealed record NativeWrite(BaseItem Item, BaseItem Parent, bool IsNew, bool HadLocator);

    private NativeWrite? PrepareNativeWrite(BaseItem item, BaseItem parent, bool skipUnchanged)
    {
        item.ParentId = parent.Id;
        item.PresentationUniqueKey = item.Id.ToString("N");
        var existing = _library.GetItemById(item.Id);
        var existingGuide = existing is LiveTvProgram && item is LiveTvProgram &&
            existing.ParentId == parent.Id && IsManaged(parent);
        if (existing is not null && ((!IsManaged(existing) && !existingGuide) ||
            existing.GetType() != item.GetType()))
            throw new IOException("Native catalogue identity collision.");
        var hasReference = VivoapkArtworkReference.TryRead(item.ProviderIds, out var reference, out var platform);
        var hadLocator = existing?.ImageInfos.Any(image =>
            VivoapkArtworkReference.IsLocator(image.Path, item.Id)) == true;
        if (skipUnchanged && existing is not null)
        {
            var oldHasReference = VivoapkArtworkReference.TryRead(existing.ProviderIds, out var oldReference, out var oldPlatform);
            if (existing.ParentId == item.ParentId && existing.ChannelId == item.ChannelId &&
                existing.PresentationUniqueKey == item.PresentationUniqueKey &&
                existing.ExternalId == item.ExternalId && existing.Name == item.Name &&
                existing.Path == item.Path && existing.IsLocked == item.IsLocked &&
                existing.IndexNumber == item.IndexNumber && existing.ParentIndexNumber == item.ParentIndexNumber &&
                existing.Tags.SequenceEqual(item.Tags, StringComparer.Ordinal) &&
                existing.Genres.SequenceEqual(item.Genres, StringComparer.Ordinal) &&
                (item.Overview is null || existing.Overview == item.Overview) &&
                (item.ProductionYear is null || existing.ProductionYear == item.ProductionYear) &&
                (item.RunTimeTicks is null || existing.RunTimeTicks == item.RunTimeTicks) &&
                (item is not LiveTvChannel live || existing is LiveTvChannel oldLive &&
                    oldLive.Number == live.Number && oldLive.ServiceName == live.ServiceName &&
                    oldLive.ChannelType == live.ChannelType) &&
                !hadLocator && oldHasReference == hasReference &&
                (!hasReference || oldReference == reference && oldPlatform == platform))
                return null;
        }
        item.DateCreated = existing?.DateCreated ?? DateTime.UtcNow;
        item.ImageInfos = (existing?.ImageInfos ?? item.ImageInfos)
            .Where(image => !VivoapkArtworkReference.IsLocator(image.Path, item.Id)).ToArray();
        item.Overview ??= existing?.Overview;
        item.ProductionYear ??= existing?.ProductionYear;
        item.RunTimeTicks ??= existing?.RunTimeTicks;
        if (existing is not null)
            item.ProviderIds = new Dictionary<string, string>(existing.ProviderIds, StringComparer.OrdinalIgnoreCase);
        item.ProviderIds.Remove(VivoapkArtworkReference.ReferenceKey);
        item.ProviderIds.Remove(VivoapkArtworkReference.PlatformKey);
        if (hasReference)
        {
            item.ProviderIds[VivoapkArtworkReference.ReferenceKey] = reference;
            item.ProviderIds[VivoapkArtworkReference.PlatformKey] = platform;
        }
        item.DateModified = DateTime.UtcNow;
        return new NativeWrite(item, parent, existing is null, hadLocator);
    }

    private async Task FinishNativeWriteAsync(NativeWrite write, CancellationToken ct)
    {
        var item = write.Item;
        // No remote placeholder: the native saver registers a real local
        // image after authorization. Remove legacy locator rows only.
        if (write.HadLocator)
            await _persistence.SaveImagesAsync(item, ct).ConfigureAwait(false);
        _library.RegisterItem(item);
    }

    private async Task SaveCatalogueBatchAsync(List<(BaseItem Item, BaseItem Parent)> batch, CancellationToken ct)
    {
        // Acquire each existing striped item lock at most once in a stable
        // order. Native navigation/artwork updates cannot race this write.
        var stripes = batch.Select(x => x.Item.Id.GetHashCode() & 63).Distinct().OrderBy(x => x).ToArray();
        var held = new List<SemaphoreSlim>(stripes.Length);
        try
        {
            foreach (var stripe in stripes)
            {
                var gate = _seriesLocks[stripe];
                await gate.WaitAsync(ct).ConfigureAwait(false);
                held.Add(gate);
            }
            var writes = new List<NativeWrite>(batch.Count);
            foreach (var (item, parent) in batch)
            {
                ct.ThrowIfCancellationRequested();
                if (PrepareNativeWrite(item, parent, true) is { } write)
                    writes.Add(write);
            }
            foreach (var group in writes.GroupBy(x => x.Parent.Id))
            {
                ct.ThrowIfCancellationRequested();
                var parent = group.First().Parent;
                var added = group.Where(x => x.IsNew).Select(x => x.Item).ToArray();
                var changed = group.Where(x => !x.IsNew).Select(x => x.Item).ToArray();
                // Persist ordinary native metadata without a synthetic image
                // URL; preserve real local images and authorized references.
                if (added.Length > 0) _library.CreateItems(added, parent, ct);
                if (changed.Length > 0)
                    await _library.UpdateItemsAsync(changed, parent, ItemUpdateType.MetadataImport, ct).ConfigureAwait(false);
                foreach (var write in group)
                    await FinishNativeWriteAsync(write, ct).ConfigureAwait(false);
            }
        }
        finally
        {
            for (var index = held.Count - 1; index >= 0; index--) held[index].Release();
        }
    }

    private async Task SaveAsync(BaseItem item, BaseItem parent, CancellationToken ct)
    {
        var write = PrepareNativeWrite(item, parent, false)!;
        if (write.IsNew)
            _library.CreateItem(item, parent);
        else
            await _library.UpdateItemAsync(item, parent, ItemUpdateType.MetadataImport, ct).ConfigureAwait(false);
        await FinishNativeWriteAsync(write, ct).ConfigureAwait(false);
    }

    private async Task UpdateMetadataAsync(BaseItem item, BaseItem parent, CancellationToken ct)
    {
        // Remove only obsolete synthetic URLs; authorized references and
        // actual local primary images stay in the native metadata.
        var legacy = item.ImageInfos.Where(image => VivoapkArtworkReference.IsLocator(image.Path, item.Id)).ToArray();
        if (legacy.Length > 0) item.RemoveImages(legacy);
        await _library.UpdateItemAsync(item, parent, ItemUpdateType.MetadataImport, ct).ConfigureAwait(false);
        if (legacy.Length > 0)
            await _persistence.SaveImagesAsync(item, ct).ConfigureAwait(false);
        _library.RegisterItem(item);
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
        // Let the original Jellyfin providers manage library-container images.
        // Provider-bound media entities remain locked in NativeItem<T>.
        collection.IsLocked = false;
        collection.PhysicalLocationsList = new[] { root };
        collection.PhysicalFolderIds = new[] { physical.Id };
        await _library.UpdateItemAsync(collection, _library.GetUserRootFolder(),
            ItemUpdateType.MetadataEdit, ct);
        // Ask Jellyfin's original collection image provider to build a cover
        // from existing local posters. No image download, custom artwork,
        // library scan or administrator credential is introduced here.
        if (!collection.HasImage(ImageType.Primary))
            _providers.QueueRefresh(collection.Id, new MetadataRefreshOptions(new DirectoryService(_fileSystem))
            {
                MetadataRefreshMode = MetadataRefreshMode.Default,
                ImageRefreshMode = MetadataRefreshMode.Default,
                IsAutomated = true,
            }, RefreshPriority.High);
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
