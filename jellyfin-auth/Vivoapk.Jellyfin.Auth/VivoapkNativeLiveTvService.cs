using Jellyfin.Data.Enums;
using MediaBrowser.Controller.Channels;
using MediaBrowser.Controller.Entities;
using MediaBrowser.Controller.Library;
using MediaBrowser.Controller.LiveTv;
using MediaBrowser.Model.Dto;
using MediaBrowser.Model.Entities;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Metadata bridge for the native TV guide. Media is supplied only
/// by the existing authenticated private playback negotiation below.</summary>
public sealed class VivoapkNativeLiveTvService : ILiveTvService
{
    private readonly ILibraryManager _library;
    public VivoapkNativeLiveTvService(ILibraryManager library) => _library = library;
    public string Name => VivoapkNativePresentation.TvServiceName;
    public string HomePageUrl => string.Empty;
    public Task<IEnumerable<ChannelInfo>> GetChannelsAsync(CancellationToken cancellationToken)
    {
        var items = _library.GetItemList(new InternalItemsQuery
        {
            IncludeItemTypes = new[] { BaseItemKind.LiveTvChannel },
            Tags = new[] { VivoapkNativePresentation.Marker }, Recursive = true,
        }).OfType<LiveTvChannel>().Where(c => c.ServiceName == Name);
        return Task.FromResult(items.Select(c => new ChannelInfo
        {
            Id = c.ExternalId, Name = c.Name, Number = c.Number, ChannelType = c.ChannelType,
            Path = c.Path, Tags = c.Tags, ImagePath = c.GetImagePath(ImageType.Primary),
        }));
    }
    public Task<IEnumerable<ProgramInfo>> GetProgramsAsync(string channelId, DateTime startDateUtc,
        DateTime endDateUtc, CancellationToken cancellationToken)
    {
        var id = _library.GetNewItemId((Name + channelId + "4").ToLowerInvariant(), typeof(LiveTvChannel));
        var items = _library.GetItemList(new InternalItemsQuery
        {
            IncludeItemTypes = new[] { BaseItemKind.LiveTvProgram }, ChannelIds = new[] { id },
        }).OfType<LiveTvProgram>().Where(p => p.EndDate > startDateUtc && p.StartDate < endDateUtc);
        return Task.FromResult(items.Select(p => new ProgramInfo
        {
            Id = p.ExternalId, ChannelId = channelId, Name = p.Name, Overview = p.Overview,
            StartDate = p.StartDate, EndDate = p.EndDate ?? p.StartDate, IsLive = p.IsLive,
        }));
    }
    public Task<List<MediaSourceInfo>> GetChannelStreamMediaSources(string channelId, CancellationToken cancellationToken)
        => Task.FromResult(new List<MediaSourceInfo>());
    public Task<MediaSourceInfo> GetChannelStream(string channelId, string streamId, CancellationToken cancellationToken)
        => Task.FromException<MediaSourceInfo>(new NotSupportedException("Use authorized native playback negotiation."));
    public Task CloseLiveStream(string id, CancellationToken cancellationToken) => Task.CompletedTask;
    public Task ResetTuner(string id, CancellationToken cancellationToken) => Task.CompletedTask;
    public Task<IEnumerable<TimerInfo>> GetTimersAsync(CancellationToken cancellationToken)
        => Task.FromResult(Enumerable.Empty<TimerInfo>());
    public Task<IEnumerable<SeriesTimerInfo>> GetSeriesTimersAsync(CancellationToken cancellationToken)
        => Task.FromResult(Enumerable.Empty<SeriesTimerInfo>());
    public Task<SeriesTimerInfo> GetNewTimerDefaultsAsync(CancellationToken cancellationToken, ProgramInfo? program = null)
        => Task.FromResult(new SeriesTimerInfo());
    private static Task UnsupportedRecording() => Task.FromException(new NotSupportedException("Subscriber recording management unavailable."));
    public Task CancelTimerAsync(string timerId, CancellationToken cancellationToken) => UnsupportedRecording();
    public Task CancelSeriesTimerAsync(string timerId, CancellationToken cancellationToken) => UnsupportedRecording();
    public Task CreateTimerAsync(TimerInfo info, CancellationToken cancellationToken) => UnsupportedRecording();
    public Task CreateSeriesTimerAsync(SeriesTimerInfo info, CancellationToken cancellationToken) => UnsupportedRecording();
    public Task UpdateTimerAsync(TimerInfo updatedTimer, CancellationToken cancellationToken) => UnsupportedRecording();
    public Task UpdateSeriesTimerAsync(SeriesTimerInfo info, CancellationToken cancellationToken) => UnsupportedRecording();
}

/// <summary>Only real native TV projections use this provider. Its opaque
/// stored path never identifies the upstream; no source opens outside the
/// native filter's authenticated owner/item/negotiation scope.</summary>
public sealed class VivoapkNativeTvSourceProvider : IMediaSourceProvider
{
    private readonly ILibraryManager _library;
    private readonly VivoapkLivePreviewChannel[] _channels;
    public VivoapkNativeTvSourceProvider(ILibraryManager library, IEnumerable<IChannel> channels)
    {
        _library = library;
        _channels = channels.OfType<VivoapkLivePreviewChannel>().ToArray();
    }
    public async Task<IEnumerable<MediaSourceInfo>> GetMediaSources(BaseItem item, CancellationToken cancellationToken)
    {
        if (!VivoapkNativePresentation.Enabled || item is not LiveTvChannel ||
            !VivoapkNativePresentation.IsManaged(item))
            return Array.Empty<MediaSourceInfo>();
        var channel = _channels.FirstOrDefault(c => _library.GetNewItemId(
            "Channel " + c.Name, typeof(MediaBrowser.Controller.Channels.Channel)) == item.ChannelId);
        if (channel is null) return Array.Empty<MediaSourceInfo>();
        var sources = (await channel.GetChannelItemMediaInfo(item.ExternalId, cancellationToken)).ToArray();
        foreach (var source in sources)
            source.Id = item.Id.ToString("N");
        return sources;
    }
    public Task<ILiveStream> OpenMediaSource(string openToken, List<ILiveStream> currentLiveStreams,
        CancellationToken cancellationToken) => Task.FromException<ILiveStream>(
            new NotSupportedException("Source opening requires authenticated private negotiation."));
}
