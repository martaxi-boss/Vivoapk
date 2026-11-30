using MediaBrowser.Controller.MediaEncoding;
using MediaBrowser.Controller.Streaming;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>
/// Opt-in compatibility experiment for stock Jellyfin 12.4. The public
/// ITranscodeManager registration is decorated, not replaced by a second
/// engine: one original manager owns every job, encoder, file and lifetime.
/// Only the already authenticated and bound native VivoAPK live HLS request
/// selects a rolling FFmpeg output policy. No patch, process or file deletion.
/// </summary>
internal sealed class StockLiveWindowTranscodeManager(
    ITranscodeManager native, IHttpContextAccessor context,
    ILogger<StockLiveWindowTranscodeManager> logger) : ITranscodeManager, IDisposable
{
    private static bool _registered;
    private int _disposed;
    internal static bool Requested =>
        Environment.GetEnvironmentVariable("VIVOAPK_STOCK_LIVE_WINDOW") == "1";

    internal static bool Ready => !Requested || _registered;

    internal static void RegisterIfRequested(IServiceCollection services)
    {
        if (!Requested)
            return;
        // Exact upstream stock v12.4 registration (before plugin registrators).
        // Refuse ambiguous registrations instead of constructing a second
        // TranscodeManager or interfering with another plugin's decorator.
        var candidates = services.Select((entry, index) => (entry, index))
            .Where(x => x.entry.ServiceType == typeof(ITranscodeManager)).ToArray();
        if (candidates.Length != 1
            || candidates[0].entry.Lifetime != ServiceLifetime.Singleton
            || candidates[0].entry.IsKeyedService
            || candidates[0].entry.ImplementationType is not Type original
            || original.FullName != "MediaBrowser.MediaEncoding.Transcoding.TranscodeManager")
            throw new InvalidOperationException("Unsupported stock transcode manager registration");
        services[candidates[0].index] = ServiceDescriptor.Singleton<ITranscodeManager>(provider =>
        {
            var accessor = provider.GetRequiredService<IHttpContextAccessor>();
            var log = provider.GetRequiredService<ILogger<StockLiveWindowTranscodeManager>>();
            // ActivatorUtilities does not own this manually constructed
            // instance; this decorator disposes it exactly once.
            var inner = (ITranscodeManager)ActivatorUtilities.CreateInstance(provider, original);
            return new StockLiveWindowTranscodeManager(inner, accessor, log);
        });
        _registered = true;
    }

    public TranscodingJob? GetTranscodingJob(string playSessionId) =>
        native.GetTranscodingJob(playSessionId);
    public TranscodingJob? GetTranscodingJob(string path, TranscodingJobType type) =>
        native.GetTranscodingJob(path, type);
    public void PingTranscodingJob(string playSessionId, bool? isUserPaused) =>
        native.PingTranscodingJob(playSessionId, isUserPaused);
    public Task KillTranscodingJobs(string deviceId, string? playSessionId, Func<string, bool> deleteFiles) =>
        native.KillTranscodingJobs(deviceId, playSessionId, deleteFiles);
    public void ReportTranscodingProgress(TranscodingJob job, StreamState state,
        TimeSpan? transcodingPosition, float? framerate, double? percentComplete,
        long? bytesTranscoded, int? bitRate) =>
        native.ReportTranscodingProgress(job, state, transcodingPosition, framerate,
            percentComplete, bytesTranscoded, bitRate);
    public TranscodingJob? OnTranscodeBeginRequest(string path, TranscodingJobType type) =>
        native.OnTranscodeBeginRequest(path, type);
    public void OnTranscodeEndRequest(TranscodingJob job) =>
        native.OnTranscodeEndRequest(job);
    public ValueTask<IDisposable> LockAsync(string outputPath, CancellationToken cancellationToken) =>
        native.LockAsync(outputPath, cancellationToken);

    public Task<TranscodingJob> StartFfMpeg(StreamState state, string outputPath,
        string commandLineArguments, Guid userId, TranscodingJobType transcodingJobType,
        CancellationTokenSource cancellationTokenSource, string? workingDirectory = null)
    {
        var http = context.HttpContext;
        if (NativePrivatePlaybackMode.IsBoundLiveSourceScope(http))
        {
            var request = state.Request;
            var parts = (http?.Request.Path.Value ?? "").Split('/', StringSplitOptions.RemoveEmptyEntries);
            var stem = Path.GetFileNameWithoutExtension(outputPath);
            // The request is already admitted by PrivateLiveRecovery.
            // Recheck the exact server-owned source/owner/item/device/session
            // and pinned output shape before changing only these native HLS flags.
            if (parts.Length != 3 || !parts[0].Equals("Videos", StringComparison.OrdinalIgnoreCase)
                || !parts[2].Equals("live.m3u8", StringComparison.OrdinalIgnoreCase)
                || !Guid.TryParse(parts[1], out var item) || item != request.Id
                || transcodingJobType != TranscodingJobType.Hls || state.TranscodingType != TranscodingJobType.Hls
                || !state.IsOutputVideo || state.MediaSource is not { IsInfiniteStream: true } source
                || !string.Equals(request.SegmentContainer, "ts", StringComparison.OrdinalIgnoreCase)
                || !Path.IsPathFullyQualified(outputPath)
                || !Path.GetExtension(outputPath).Equals(".m3u8", StringComparison.OrdinalIgnoreCase)
                || string.IsNullOrEmpty(stem) || !stem.All(char.IsAsciiHexDigit)
                || !NativePrivatePlaybackMode.MatchesBoundLiveEncoder(http, userId, item,
                    source.Path, request.DeviceId, request.PlaySessionId))
                throw new InvalidOperationException("Unexpected bound stock live encoder");
            commandLineArguments = StockLiveWindowArguments.Rewrite(commandLineArguments);
            logger.LogInformation("VIVOAPK_STOCK_LIVE_NATIVE_WINDOW_OPTIONS=PASS");
        }
        // All finite streams, ordinary Jellyfin streams and the original
        // manager's lifecycle operations are forwarded unchanged.
        return native.StartFfMpeg(state, outputPath, commandLineArguments, userId,
            transcodingJobType, cancellationTokenSource, workingDirectory);
    }

    public void Dispose()
    {
        if (Interlocked.Exchange(ref _disposed, 1) == 0 && native is IDisposable disposable)
            disposable.Dispose();
    }
}

internal static class StockLiveWindowArguments
{
    private const string Original = " -hls_playlist_type event -hls_list_size 0 -y ";
    private const string Rolling = " -hls_list_size 12 -hls_delete_threshold 12 -hls_flags delete_segments+temp_file -y ";

    internal static string Rewrite(string args)
    {
        // FFmpeg EVENT forces list size 0. Only the exact native MPEG-TS
        // live output suffix is accepted; never alter finite/VOD arguments,
        // paths, codecs, bitrates, input or other FFmpeg parameters.
        int offset = args.IndexOf(Original, StringComparison.Ordinal);
        if (offset < 0 || offset != args.LastIndexOf(Original, StringComparison.Ordinal)
            || !args.Contains(" -f hls ", StringComparison.Ordinal)
            || !args.Contains(" -hls_segment_type mpegts ", StringComparison.Ordinal)
            || args.IndexOf(" -hls_playlist_type ", StringComparison.Ordinal) != offset
            || args.LastIndexOf(" -hls_playlist_type ", StringComparison.Ordinal) != offset
            || args.IndexOf(" -hls_list_size ", StringComparison.Ordinal) != offset + " -hls_playlist_type event".Length
            || args.LastIndexOf(" -hls_list_size ", StringComparison.Ordinal) != offset + " -hls_playlist_type event".Length
            || args.Contains(" -hls_delete_threshold ", StringComparison.Ordinal)
            || args.Contains(" -hls_flags ", StringComparison.Ordinal))
            throw new InvalidOperationException("Unexpected stock live HLS arguments");
        return args[..offset] + Rolling + args[(offset + Original.Length)..];
    }
}
