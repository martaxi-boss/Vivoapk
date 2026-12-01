using System.Collections.Concurrent;
using System.Globalization;
using System.Text.Json;
using System.Text.Json.Nodes;
using MediaBrowser.Common.Configuration;
using MediaBrowser.Controller.Channels;
using MediaBrowser.Controller.MediaEncoding;
using MediaBrowser.Controller.Session;
using Microsoft.Extensions.Hosting;
using MediaBrowser.Controller.Entities;
using MediaBrowser.Controller.Library;
using MediaBrowser.Model.Library;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Caching.Memory;
using System.Text.RegularExpressions;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>
/// Native private playback guard, inactive in the ordinary default mode.
/// The old non-private fixture observer is used only by the separate lab.
/// No real provider media is enabled without an explicit trusted host opt-in.
/// </summary>
public sealed class NativePlaybackFilter : IStartupFilter
{
    // The experiment is compiled only into the disposable fixture plugin.
    // No filesystem sweep, global cache deletion, external process or service.
    private const long FixtureIdleMilliseconds = 80000;
    private readonly ConcurrentDictionary<string, FixtureRecovery> _recoveries = new(StringComparer.OrdinalIgnoreCase);

    private readonly PrivateLiveRecovery _privateLive = new("X-Vivoapk-Playback-Guard");

    private sealed class FixtureRecovery(TranscodingJob job)
    {
        internal readonly TranscodingJob Job = job;
        internal long LastMediaRequest = Environment.TickCount64;
    }

    private static bool MatchesFixtureJob(TranscodingJob? job, string device, string session)
    {
        return job is not null && job.Type == TranscodingJobType.Hls && !string.IsNullOrWhiteSpace(job.Path) &&
            string.Equals(job.DeviceId, device, StringComparison.Ordinal) &&
            string.Equals(job.PlaySessionId, session, StringComparison.OrdinalIgnoreCase) &&
            Uri.TryCreate(job.MediaSource?.Path, UriKind.Absolute, out var origin) &&
            origin.IsLoopback && origin.Scheme == "http" && origin.Port >= 1024 &&
            origin.AbsolutePath == "/fixture/native.ts" &&
            origin.UserInfo.Length == 0 && origin.Query.Length == 0 && origin.Fragment.Length == 0;
    }

    private void ObserveFixtureSegment(HttpContext http, Guid owner, Guid itemId, ILogger logger)
    {
        if (Environment.GetEnvironmentVariable("VIVOAPK_CI_LONG_CACHE") != "1" ||
            !HttpMethods.IsGet(http.Request.Method) || http.Response.StatusCode != 200 ||
            !(http.Request.Path.Value ?? "").Contains("/hls1/", StringComparison.OrdinalIgnoreCase))
            return;

        var values = http.Request.Query["PlaySessionId"];
        var device = http.User.FindFirst("Jellyfin-DeviceId")?.Value;
        if (values.Count != 1 || !Guid.TryParse(values[0], out _) ||
            string.IsNullOrWhiteSpace(device))
            return;

        var session = values[0]!;
        var manager = http.RequestServices.GetRequiredService<ITranscodeManager>();
        var job = manager.GetTranscodingJob(session);
        if (!MatchesFixtureJob(job, device, session))
            return;

        var state = new FixtureRecovery(job!);
        var existing = _recoveries.GetOrAdd(session, state);
        if (!ReferenceEquals(existing.Job, job))
            return; // Ambiguous or replaced job: never recover.
        Interlocked.Exchange(ref existing.LastMediaRequest, Environment.TickCount64);
        if (!ReferenceEquals(existing, state))
            return;

        logger.LogInformation("Native fixture job observed: cleaner={Cleaner}, downloadTicks={DownloadTicks}, active={Active}",
            job!.TranscodingSegmentCleaner is not null, job.DownloadPositionTicks, job.ActiveRequestCount);
        var stopping = http.RequestServices.GetRequiredService<IHostApplicationLifetime>().ApplicationStopping;
        var sessions = http.RequestServices.GetRequiredService<ISessionManager>();
        var config = http.RequestServices.GetService<IConfigurationManager>();
        _ = RecoverAbandonedFixtureAsync(manager, sessions, config, session, device, owner, itemId, state, logger, stopping);
    }

    // Read-only diagnostics for the exact v12.4 cleaner prerequisites.
    // No alteration of its timers, configuration, jobs or segment files.
    private static void ObserveNativeCleanerEligibility(TranscodingJob job,
        IConfigurationManager? config, ILogger logger)
    {
        try
        {
            var options = config?.GetEncodingOptions();
            var keep = Math.Max(options?.SegmentKeepSeconds ?? 20, 20);
            var ticks = job.DownloadPositionTicks;
            var cutoff = ticks.GetValueOrDefault() - TimeSpan.FromSeconds(keep).Ticks;
            var eligible = cutoff > 0 ? job.GetHighestServedSegmentIndexEndingAtOrBefore(cutoff) : null;
            var matching = 0;
            var earliest = int.MaxValue;
            var latest = -1;
            var scanned = 0;
            var path = job.Path!;
            var root = Environment.GetEnvironmentVariable("RUNNER_TEMP");
            var directory = Path.GetDirectoryName(path);
            var stem = Path.GetFileNameWithoutExtension(path);
            // Restrict enumeration to the disposable runner and this observed
            // playlist's own segment namespace. Never output paths or names.
            if (root is not null && directory is not null &&
                Path.GetFullPath(directory).StartsWith(
                    Path.GetFullPath(root).TrimEnd(Path.DirectorySeparatorChar) + Path.DirectorySeparatorChar,
                    StringComparison.Ordinal) && stem.Length > 0 &&
                stem.All(char.IsAsciiHexDigit))
            {
                foreach (var file in Directory.EnumerateFiles(directory, stem + "*.ts").Take(512))
                {
                    scanned++;
                    var name = Path.GetFileNameWithoutExtension(file);
                    if (!name.StartsWith(stem, StringComparison.Ordinal) ||
                        !int.TryParse(name.AsSpan(stem.Length), NumberStyles.None,
                            CultureInfo.InvariantCulture, out var index))
                        continue;
                    earliest = Math.Min(earliest, index);
                    latest = Math.Max(latest, index);
                    if (eligible.HasValue && index >= 0 && index <= eligible.Value)
                        matching++;
                }
            }
            logger.LogInformation("VIVOAPK_LAB_NATIVE_CLEANER_DIAG configAvailable={Config} enabled={Enabled} keepSec={Keep} eligibleIndex={Eligible} matchingOldTs={Matching} scannedTs={Scanned} minIndex={Min} maxIndex={Max} isHls={Hls}",
                options is not null, options?.EnableSegmentDeletion, keep, eligible,
                matching, scanned, earliest == int.MaxValue ? -1 : earliest, latest,
                job.Type == TranscodingJobType.Hls);
        }
        catch (Exception ex)
        {
            logger.LogWarning("VIVOAPK_LAB_NATIVE_CLEANER_DIAG_ERROR ({ErrorType})", ex.GetType().Name);
        }
    }

    private async Task RecoverAbandonedFixtureAsync(ITranscodeManager manager, ISessionManager sessions,
        IConfigurationManager? config, string session,
        string device, Guid owner, Guid itemId, FixtureRecovery state, ILogger logger, CancellationToken stopping)
    {
        try
        {
            // Bounded observation of this exact finite fixture, not a general
            // playback watchdog. Only the synthetic job may be recovered while
            // FFmpeg is still running, after both genuine idle checks pass.
            var started = Environment.TickCount64;
            var lastDiagnostic = started - 20000;
            while (Environment.TickCount64 - started < 240000)
            {
                await Task.Delay(1000, stopping).ConfigureAwait(false);
                var job = manager.GetTranscodingJob(session);
                if (!ReferenceEquals(job, state.Job) || !MatchesFixtureJob(job, device, session))
                    return;
                // Native automatic progress may keep LastPingDate fresh even
                // after the client vanished. Use the actual client check-in
                // of the uniquely matched synthetic account/device/item.
                var matches = sessions.Sessions.Where(candidate =>
                    candidate.UserId == owner && string.Equals(candidate.DeviceId, device, StringComparison.Ordinal)
                    && candidate.NowPlayingItem?.Id == itemId).Take(2).ToArray();
                var client = matches.Length == 1 ? matches[0] : null;
                var actualIdle = client is null || client.LastPlaybackCheckIn == default
                    ? -1d : (DateTime.UtcNow - client.LastPlaybackCheckIn).TotalMilliseconds;
                var mediaIdle = Environment.TickCount64 - Interlocked.Read(ref state.LastMediaRequest);
                if (Environment.TickCount64 - lastDiagnostic >= 20000)
                {
                    lastDiagnostic = Environment.TickCount64;
                    logger.LogInformation("VIVOAPK_LAB_NATIVE_JOB_STATE cleaner={Cleaner} ticks={Ticks} active={Active} exited={Exited} paused={Paused} matchedClients={Matches} realIdleMs={RealIdle} mediaIdleMs={MediaIdle} pingIdleMs={PingIdle}",
                        job!.TranscodingSegmentCleaner is not null, job.DownloadPositionTicks, job.ActiveRequestCount,
                        job.HasExited, job.IsUserPaused, matches.Length, (long)actualIdle, mediaIdle,
                        (long)(DateTime.UtcNow - job.LastPingDate).TotalMilliseconds);
                    ObserveNativeCleanerEligibility(job, config, logger);
                }
                if (client is null || client.PlayState.IsPaused || actualIdle < FixtureIdleMilliseconds ||
                    mediaIdle < FixtureIdleMilliseconds || job!.IsUserPaused || job.ActiveRequestCount > 0)
                    continue;

                // The native operation is scoped to the observed job's own
                // play-session ID and exact native playlist. No other path is
                // authorized for deletion. This is intentionally lab-only.
                var path = job.Path!;
                if (!ReferenceEquals(manager.GetTranscodingJob(session), state.Job))
                    return;
                if (client.UserId != owner || !string.Equals(client.DeviceId, device, StringComparison.Ordinal) ||
                    client.NowPlayingItem?.Id != itemId || client.PlayState.IsPaused || job.IsUserPaused ||
                    (DateTime.UtcNow - client.LastPlaybackCheckIn).TotalMilliseconds < FixtureIdleMilliseconds ||
                    Environment.TickCount64 - Interlocked.Read(ref state.LastMediaRequest) < FixtureIdleMilliseconds ||
                    job.ActiveRequestCount > 0)
                    continue;
                var exitedBeforeRecovery = job.HasExited;
                // Scope remains the known synthetic fixture, exact observed job,
                // native play-session ID, and playlist. No direct process/file operation.
                await manager.KillTranscodingJobs(device, session,
                    candidate => string.Equals(candidate, path, StringComparison.Ordinal)).ConfigureAwait(false);
                logger.LogInformation("VIVOAPK_LAB_NATIVE_ABANDONED_SESSION_RECOVERY invoked=true exitedBeforeRecovery={ExitedBefore} jobRemoved={Removed}",
                    exitedBeforeRecovery, manager.GetTranscodingJob(session) is null);
                return;
            }
            logger.LogInformation("VIVOAPK_LAB_NATIVE_ABANDONED_SESSION_RECOVERY=NOT_ELIGIBLE");
        }
        catch (OperationCanceledException) when (stopping.IsCancellationRequested)
        {
        }
        catch (Exception ex)
        {
            // Do not print exception text that might contain paths or tokens.
            logger.LogWarning("VIVOAPK_LAB_NATIVE_ABANDONED_SESSION_RECOVERY=FAIL ({ErrorType})", ex.GetType().Name);
        }
        finally
        {
            _recoveries.TryRemove(session, out _);
        }
    }

    public Action<IApplicationBuilder> Configure(Action<IApplicationBuilder> next)
    {
        return app =>
        {
            app.Use(async (HttpContext http, RequestDelegate downstream) =>
            {
                if (!NativePlaybackLab.Enabled && !NativePrivatePlaybackMode.Required)
                {
                    await downstream(http).ConfigureAwait(false);
                    return;
                }

                var parts = (http.Request.Path.Value ?? "")
                    .Split('/', StringSplitOptions.RemoveEmptyEntries);
                var media = parts.Length >= 2 &&
                    (parts[0].Equals("Videos", StringComparison.OrdinalIgnoreCase) ||
                     parts[0].Equals("Audio", StringComparison.OrdinalIgnoreCase));
                var info = parts.Length >= 3 &&
                    parts[0].Equals("Items", StringComparison.OrdinalIgnoreCase) &&
                    parts[2].Equals("PlaybackInfo", StringComparison.OrdinalIgnoreCase);
                if (NativePrivatePlaybackMode.Required &&
                    ((parts.Length > 0 && parts[0].Equals("LiveStreams", StringComparison.OrdinalIgnoreCase))
                    || (parts.Length >= 3 && parts[0].Equals("Items", StringComparison.OrdinalIgnoreCase)
                        && (parts[2].Equals("Download", StringComparison.OrdinalIgnoreCase)
                            || parts[2].Equals("File", StringComparison.OrdinalIgnoreCase)))
                    || (info && parts.Length != 3)))
                {
                    Reject(http, http.RequestServices.GetRequiredService<ILogger<NativePlaybackFilter>>());
                    return;
                }
                if (NativePrivatePlaybackMode.PrivateRoutes)
                {
                    var route = "/" + string.Join("/", parts);
                    var log = http.RequestServices.GetRequiredService<ILogger<NativePlaybackFilter>>();
                    if (route.Equals("/Sessions/Playing/Ping", StringComparison.OrdinalIgnoreCase))
                    {
                        var ids = http.Request.Query["PlaySessionId"];
                        var item = ids.Count == 1 ? _privateLive.ItemForSession(ids[0]!) : Guid.Empty;
                        if (!HttpMethods.IsPost(http.Request.Method) || item == Guid.Empty)
                        {
                            Reject(http, log);
                            return;
                        }
                        var pingOwner = await NativePlaybackAuthorization.AuthorizeAsync(
                            http, item, NativePrivatePlaybackMode.IsAccountAllowed).ConfigureAwait(false);
                        await _privateLive.ReportAsync(http, downstream, pingOwner, item, ids[0]!)
                            .ConfigureAwait(false);
                        return;
                    }
                    var stopped = route.Equals("/Sessions/Playing/Stopped", StringComparison.OrdinalIgnoreCase);
                    if (stopped || route.Equals("/Sessions/Playing", StringComparison.OrdinalIgnoreCase)
                        || route.Equals("/Sessions/Playing/Progress", StringComparison.OrdinalIgnoreCase))
                    {
                        if (!HttpMethods.IsPost(http.Request.Method))
                            Reject(http, log);
                        else
                            await PrivateFixtureReportAsync(http, downstream, stopped).ConfigureAwait(false);
                        return;
                    }
                    if (route.Equals("/Videos/ActiveEncodings", StringComparison.OrdinalIgnoreCase))
                    {
                        var ids = http.Request.Query["PlaySessionId"];
                        var devices = http.Request.Query["DeviceId"];
                        var item = ids.Count == 1 ? _privateLive.ItemForSession(ids[0]!) : Guid.Empty;
                        if (!HttpMethods.IsDelete(http.Request.Method) || item == Guid.Empty
                            || devices.Count != 1 || string.IsNullOrEmpty(devices[0])
                            || http.Request.Query.Any(p => p.Value.Count != 1))
                        {
                            Reject(http, log);
                            return;
                        }
                        var encodingOwner = await NativePlaybackAuthorization.AuthorizeAsync(
                            http, item, NativePrivatePlaybackMode.IsAccountAllowed).ConfigureAwait(false);
                        await _privateLive.RestartEncodingAsync(http, encodingOwner, item,
                            ids[0]!, devices[0]!).ConfigureAwait(false);
                        return;
                    }
                    if (parts.Any(p => p.Equals("PlayingItems", StringComparison.OrdinalIgnoreCase)))
                    {
                        await LegacyFixtureReportAsync(http, downstream, parts, log).ConfigureAwait(false);
                        return;
                    }
                }
                if (!media && !info)
                {
                    await downstream(http).ConfigureAwait(false);
                    return;
                }

                // Fixture-only response marker proves that the guard actually
                // ran, independent of a successful or unsuccessful core action.
                var services = http.RequestServices;
                var logger = services.GetRequiredService<ILogger<NativePlaybackFilter>>();
                if (!Guid.TryParse(parts[1], out var id))
                {
                    Reject(http, logger);
                    return;
                }
                var owner = await NativePlaybackAuthorization.AuthorizeAsync(
                    http, id, NativePrivatePlaybackMode.IsAccountAllowed).ConfigureAwait(false);
                if (owner == Guid.Empty)
                {
                    Reject(http, logger);
                    return;
                }

                http.Response.Headers.CacheControl = "no-store";
                http.Response.Headers["X-Vivoapk-Playback-Guard"] = "allowed";
                if (NativePrivatePlaybackMode.PrivateRoutes && info)
                    await PrivatePlaybackInfoAsync(http, downstream, owner, id).ConfigureAwait(false);
                else if (NativePrivatePlaybackMode.PrivateRoutes && media)
                {
                    if (NativePrivatePlaybackMode.Required)
                    {
                        var user = services.GetRequiredService<IUserManager>().GetUserById(owner);
                        var entity = user is null ? null :
                            services.GetRequiredService<ILibraryManager>().GetItemById<BaseItem>(id, user);
                        if (!NativePrivatePlaybackMode.AllowsCacheKey(entity?.ExternalId))
                        {
                            Reject(http, logger);
                            return;
                        }
                    NativePrivatePlaybackMode.EnterSourceScope(http, owner, entity!.ExternalId!,
                        VivoapkNativePresentation.Enabled && VivoapkNativePresentation.IsManaged(entity));
                    }
                    try
                    {
                        await _privateLive.HandleAsync(http, downstream, owner, id, logger).ConfigureAwait(false);
                    }
                    finally { NativePrivatePlaybackMode.ExitSourceScope(http); }
                }
                else
                    await downstream(http).ConfigureAwait(false);
                if (media && !NativePrivatePlaybackMode.Required)
                    ObserveFixtureSegment(http, owner, id, logger);
            });
            next(app);
        };
    }

    private async Task PrivatePlaybackInfoAsync(HttpContext http, RequestDelegate downstream, Guid owner, Guid item)
    {
        // ChannelManager v12.4 caches dynamic sources for five minutes under
        // the exact ExternalId. The old source is a retired private capability.
        // Admit a single new negotiation BEFORE evicting that one entry.
        // Authorization already confirmed the exact visible item and owner.
        string stage = "admission";
        bool reserved = false;
        bool bound = false;
        string? cacheKey = null;
        bool nativeProjection = false;
        IMemoryCache? cache = null;
        var services = http.RequestServices;
        var logger = services.GetRequiredService<ILogger<NativePlaybackFilter>>();
        if (NativePrivatePlaybackMode.PrivateRoutes)
        {
            var user = services.GetRequiredService<IUserManager>().GetUserById(owner);
            var entity = user is null ? null :
                services.GetRequiredService<ILibraryManager>().GetItemById<BaseItem>(item, user);
            cacheKey = entity?.ExternalId;
            nativeProjection = VivoapkNativePresentation.Enabled && entity is not null &&
                VivoapkNativePresentation.IsManaged(entity);
            if (!NativePrivatePlaybackMode.AllowsCacheKey(cacheKey))
            {
                logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_ADMISSION_REFUSED=source_scope");
                Reject(http, logger);
                return;
            }
            if (NativePrivatePlaybackMode.Required
                && !await ValidateNegotiationSelectorsAsync(http, owner, item).ConfigureAwait(false))
            {
                logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_ADMISSION_REFUSED=selectors");
                Reject(http, logger);
                return;
            }
            var admitted = NativePrivatePlaybackMode.Required
                ? await _privateLive.TryBeginNegotiationAsync(owner,
                    http.User.FindFirst("Jellyfin-DeviceId")?.Value, http.RequestAborted).ConfigureAwait(false)
                : _privateLive.TryBeginNegotiation(owner);
            if (!admitted)
            {
                logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_ADMISSION_REFUSED=session_capacity");
                Reject(http, logger);
                return;
            }
            reserved = true;
            cache = services.GetRequiredService<IMemoryCache>();
        }
        // This authorized response is parsed and projected as JSON below.
        // The native response-compression middleware runs inside this guard;
        // accepting browser Brotli/gzip here would put compressed bytes into
        // the JSON buffer. Disable encoding for this one negotiation only,
        // then restore the request header after the final response is written.
        var hadAcceptEncoding = http.Request.Headers.TryGetValue("Accept-Encoding", out var acceptEncoding);
        http.Request.Headers.Remove("Accept-Encoding");
        var original = http.Response.Body;
        await using var buffer = new MemoryStream();
        http.Response.Body = buffer;
        try
        {
            if (reserved)
            {
                cache!.Remove(cacheKey!);
                if (NativePrivatePlaybackMode.Required)
                    NativePrivatePlaybackMode.EnterSourceScope(http, owner, cacheKey!,
                        nativeProjection);
            }
            stage = "native_response";
            await downstream(http).ConfigureAwait(false);
            logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_STATUS={Status}", http.Response.StatusCode);
            if (buffer.Length > 512 * 1024)
                throw new InvalidOperationException("Oversized fixture playback response");
            if (http.Response.StatusCode == 200)
            {
                stage = "parse_response";
                buffer.Position = 0;
                var node = await JsonNode.ParseAsync(buffer, cancellationToken: http.RequestAborted)
                    .ConfigureAwait(false) ?? throw new InvalidOperationException("Missing playback response");
                // Fixed shape diagnostics only: never log source paths, IDs,
                // credentials, provider response bodies or exception messages.
                var diagnosticSources = node["MediaSources"] as JsonArray;
                var diagnosticMedia = diagnosticSources?.FirstOrDefault() as JsonObject;
                bool? Flag(string name) => diagnosticMedia?[name] is JsonValue flag
                    && flag.TryGetValue<bool>(out var value) ? value : null;
                var diagnosticRoute = diagnosticMedia?["TranscodingUrl"] is JsonValue routeValue
                    && routeValue.TryGetValue<string>(out var routeText) ? routeText : null;
                var diagnosticPath = diagnosticRoute?.Split('?', 2)[0];
                var routeKind = diagnosticPath?.EndsWith("/master.m3u8", StringComparison.OrdinalIgnoreCase) == true ? "master_hls"
                    : diagnosticPath?.EndsWith("/main.m3u8", StringComparison.OrdinalIgnoreCase) == true ? "finite_hls"
                    : diagnosticPath?.EndsWith("/live.m3u8", StringComparison.OrdinalIgnoreCase) == true ? "live_hls"
                    : diagnosticRoute is null ? "absent" : "other";
                logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_SHAPE sources={Count} direct={Direct} stream={Stream} transcode={Transcode} infinite={Infinite} route={Route}",
                    diagnosticSources?.Count ?? 0, Flag("SupportsDirectPlay"), Flag("SupportsDirectStream"),
                    Flag("SupportsTranscoding"), Flag("IsInfiniteStream"), routeKind);
                stage = "sanitize_response";
                PrivatePlaybackResponse.SanitizePlaybackInfo(node);
                bool progressive = PrivateNativeProgressive.Enabled && PrivateNativeProgressive.IsDirect(node, item);
                if (progressive)
                {
                    if (!NativePlaybackAuthorization.TryGetExplicitToken(http.Request, out var token)
                        || http.User.FindFirst("Jellyfin-DeviceId")?.Value is not string device)
                        throw new InvalidOperationException("Missing private progressive identity");
                    var serverBase = http.Request.Scheme + "://" + http.Request.Host.ToUriComponent()
                        + http.Request.PathBase.ToUriComponent();
                    stage = "constrain_progressive";
                    PrivateNativeProgressive.Constrain(node, item, token, device, serverBase);
                }
                else
                {
                    stage = "constrain_hls";
                    PrivatePlaybackResponse.ConstrainHlsSegments(node, item);
                }
                if (reserved)
                {
                    stage = "bind_session";
                    if (node is not JsonObject response || response["MediaSources"] is not JsonArray sources
                        || sources.Count != 1 || sources[0] is not JsonObject media
                        || (!progressive && (media["TranscodingUrl"] is not JsonValue url
                            || !url.TryGetValue<string>(out var route) || string.IsNullOrEmpty(route)
                            || (NativePrivatePlaybackMode.Required && !IsNativeHlsRoute(route, item))))
                        || !await _privateLive.BindAsync(node, owner, item, http, progressive)
                            .ConfigureAwait(false))
                        throw new InvalidOperationException("Private fixture play session not bound");
                    bound = true;
                }
                var content = JsonSerializer.SerializeToUtf8Bytes(node);
                http.Response.ContentLength = content.Length;
                http.Response.Body = original;
                await original.WriteAsync(content, http.RequestAborted).ConfigureAwait(false);
            }
            else
            {
                buffer.Position = 0;
                http.Response.Body = original;
                await buffer.CopyToAsync(original, http.RequestAborted).ConfigureAwait(false);
            }
        }
        catch (Exception ex) when (ex is InvalidOperationException or JsonException)
        {
            logger.LogInformation("VIVOAPK_PRIVATE_NEGOTIATION_REFUSED stage={Stage} type={Type}", stage, ex.GetType().Name);
            http.Response.Body = original;
            if (http.Response.HasStarted)
                http.Abort();
            else
            {
                http.Response.StatusCode = 404;
                http.Response.ContentLength = 0;
            }
        }
        finally
        {
            if (hadAcceptEncoding)
                http.Request.Headers["Accept-Encoding"] = acceptEncoding;
            else
                http.Request.Headers.Remove("Accept-Encoding");
            NativePrivatePlaybackMode.ExitSourceScope(http);
            http.Response.Body = original;
            if (reserved)
            {
                try
                {
                    if (!bound)
                    {
                        using var deadline = new CancellationTokenSource(TimeSpan.FromSeconds(8));
                        await services.GetRequiredService<PrivateNativeHls>()
                            .ReleaseUnstartedAsync(owner, deadline.Token).ConfigureAwait(false);
                        cache!.Remove(cacheKey!);
                    }
                }
                catch (Exception ex)
                {
                    logger.LogWarning("VIVOAPK_PRIVATE_NEGOTIATION_RELEASE=FAIL ({Type})", ex.GetType().Name);
                }
                finally { _privateLive.EndNegotiation(owner); }
            }
        }
    }

    private static bool IsNativeHlsRoute(string route, Guid item)
    {
        if (route.StartsWith("//", StringComparison.Ordinal) || route.Contains("://", StringComparison.Ordinal)
            || route.Contains('\\') || route.Contains('#'))
            return false;
        var path = route.Split('?', 2)[0].TrimStart('/').Split('/');
        return path.Length == 3 && path[0].Equals("Videos", StringComparison.OrdinalIgnoreCase)
            && Guid.TryParse(path[1], out var actual) && actual == item
            && (path[2].Equals("master.m3u8", StringComparison.OrdinalIgnoreCase)
                || path[2].Equals("main.m3u8", StringComparison.OrdinalIgnoreCase)
                || path[2].Equals("live.m3u8", StringComparison.OrdinalIgnoreCase));
    }

    private static async Task<bool> ValidateNegotiationSelectorsAsync(HttpContext http, Guid owner, Guid item)
    {
        bool Valid(string name, string? value)
        {
            if (string.IsNullOrEmpty(value))
                return true;
            if (name.Equals("UserId", StringComparison.OrdinalIgnoreCase))
                return Guid.TryParse(value, out var id) && id == owner;
            if (name.Equals("MediaSourceId", StringComparison.OrdinalIgnoreCase))
                return Guid.TryParse(value, out var id) && id == item;
            if (name.Equals("LiveStreamId", StringComparison.OrdinalIgnoreCase)
                || name.Equals("Params", StringComparison.OrdinalIgnoreCase))
                return false;
            if (name.Equals("DeviceId", StringComparison.OrdinalIgnoreCase))
                return value == http.User.FindFirst("Jellyfin-DeviceId")?.Value;
            return true;
        }
        if ((!HttpMethods.IsPost(http.Request.Method) && !HttpMethods.IsGet(http.Request.Method))
            || http.Request.Query.Any(p => p.Value.Count != 1 || !Valid(p.Key, p.Value[0])))
            return false;
        var length = http.Request.ContentLength;
        if (length is null or 0)
            return !http.Request.Headers.ContainsKey("Transfer-Encoding");
        if (length is < 0 or > 262144 || !HttpMethods.IsPost(http.Request.Method))
            return false;
        http.Request.EnableBuffering(32768, 262144);
        try
        {
            using var json = await JsonDocument.ParseAsync(http.Request.Body,
                cancellationToken: http.RequestAborted).ConfigureAwait(false);
            var names = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
            foreach (var prop in json.RootElement.EnumerateObject())
            {
                if (!names.Add(prop.Name))
                    return false;
                if (new[] { "UserId", "MediaSourceId", "LiveStreamId", "Params", "DeviceId" }
                    .Contains(prop.Name, StringComparer.OrdinalIgnoreCase)
                    && prop.Value.ValueKind != JsonValueKind.Null
                    && (prop.Value.ValueKind != JsonValueKind.String || !Valid(prop.Name, prop.Value.GetString())))
                    return false;
            }
            return true;
        }
        catch (Exception ex) when (ex is InvalidOperationException or JsonException or IOException)
        {
            return false;
        }
        finally { http.Request.Body.Position = 0; }
    }

    // Only the exact pinned PlaystateController legacy paths, with a single
    // explicit session and consistent route/query owner and media identity.
    private async Task LegacyFixtureReportAsync(HttpContext http, RequestDelegate downstream,
        string[] parts, ILogger logger)
    {
        bool scoped = parts.Length >= 4 && parts[0].Equals("Users", StringComparison.OrdinalIgnoreCase);
        int offset = scoped ? 2 : 0;
        bool progress = parts.Length == offset + 3
            && parts[^1].Equals("Progress", StringComparison.OrdinalIgnoreCase);
        bool stopped = HttpMethods.IsDelete(http.Request.Method);
        var query = http.Request.Query;
        var ids = query["PlaySessionId"];
        var sources = query["MediaSourceId"];
        if ((!progress && parts.Length != offset + 2)
            || (stopped ? progress : !HttpMethods.IsPost(http.Request.Method))
            || !parts[offset].Equals("PlayingItems", StringComparison.OrdinalIgnoreCase)
            || !Guid.TryParse(parts[offset + 1], out var item) || item == Guid.Empty
            || ids.Count != 1 || !Guid.TryParse(ids[0], out _)
            || query.Any(p => p.Value.Count != 1)
            || (sources.Count == 1 && !string.IsNullOrEmpty(sources[0])
                && (!Guid.TryParse(sources[0], out var sourceItem) || sourceItem != item))
            || query["LiveStreamId"].Any(v => !string.IsNullOrEmpty(v))
            || query["Params"].Any(v => !string.IsNullOrEmpty(v)))
        {
            Reject(http, logger);
            return;
        }
        var owner = await NativePlaybackAuthorization.AuthorizeAsync(http, item,
            NativePrivatePlaybackMode.IsAccountAllowed).ConfigureAwait(false);
        var userIds = query["UserId"];
        var devices = query["DeviceId"];
        if (owner == Guid.Empty || (scoped && (!Guid.TryParse(parts[1], out var routeOwner) || routeOwner != owner))
            || (userIds.Count == 1 && (!Guid.TryParse(userIds[0], out var queryOwner) || queryOwner != owner))
            || (devices.Count == 1 && devices[0] != http.User.FindFirst("Jellyfin-DeviceId")?.Value))
        {
            Reject(http, logger);
            return;
        }
        if (stopped)
            await _privateLive.StopAsync(http, downstream, owner, item, ids[0]!).ConfigureAwait(false);
        else
            await _privateLive.ReportAsync(http, downstream, owner, item, ids[0]!).ConfigureAwait(false);
    }

    private async Task PrivateFixtureReportAsync(HttpContext http, RequestDelegate downstream, bool stopped)
    {
        var logger = http.RequestServices.GetRequiredService<ILogger<NativePlaybackFilter>>();
        if (http.Request.ContentLength is not long length || length is < 1 or > 262144)
        {
            Reject(http, logger);
            return;
        }
        Guid item = Guid.Empty;
        string? session = null;
        string? source = null;
        IReadOnlyList<Guid>? queue = null;
        http.Request.EnableBuffering();
        try
        {
            using var json = await JsonDocument.ParseAsync(http.Request.Body,
                cancellationToken: http.RequestAborted).ConfigureAwait(false);
            var fields = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
            foreach (var prop in json.RootElement.EnumerateObject())
            {
                if (!fields.Add(prop.Name))
                    throw new InvalidOperationException("Duplicate stop field");
                if (prop.Name.Equals("ItemId", StringComparison.OrdinalIgnoreCase))
                    Guid.TryParse(prop.Value.GetString(), out item);
                if (prop.Name.Equals("PlaySessionId", StringComparison.OrdinalIgnoreCase))
                    session = prop.Value.GetString();
                if (prop.Name.Equals("MediaSourceId", StringComparison.OrdinalIgnoreCase))
                    source = prop.Value.GetString();
                if (prop.Name.Equals("Item", StringComparison.OrdinalIgnoreCase)
                    && prop.Value.ValueKind != JsonValueKind.Null)
                    throw new InvalidOperationException("Uncertified embedded playback identity");
                if (prop.Name.Equals("NowPlayingQueue", StringComparison.OrdinalIgnoreCase)
                    && prop.Value.ValueKind != JsonValueKind.Null)
                    queue = PrivateNativeReportQueue.Read(prop.Value);
                if (prop.Name.Equals("LiveStreamId", StringComparison.OrdinalIgnoreCase)
                    && !string.IsNullOrEmpty(prop.Value.GetString()))
                    throw new InvalidOperationException("Alternate playback source");
            }
        }
        catch (Exception ex) when (ex is JsonException or InvalidOperationException)
        {
            Reject(http, logger);
            return;
        }
        finally { http.Request.Body.Position = 0; }
        if (item == Guid.Empty || session is null || !Guid.TryParse(session, out _)
            || (!string.IsNullOrEmpty(source) && (!Guid.TryParse(source, out var sourceItem) || sourceItem != item)))
        {
            Reject(http, logger);
            return;
        }
        var owner = await NativePlaybackAuthorization.AuthorizeAsync(http, item,
            NativePrivatePlaybackMode.IsAccountAllowed).ConfigureAwait(false);
        if (queue is not null && (owner == Guid.Empty
            || !NativePlaybackAuthorization.QueueItemsVisible(http, owner, queue)))
        {
            Reject(http, logger);
            return;
        }
        if (NativePrivatePlaybackMode.PrivateRoutes)
        {
            if (owner == Guid.Empty)
            {
                Reject(http, logger);
                return;
            }
            if (stopped)
                await _privateLive.StopAsync(http, downstream, owner, item, session).ConfigureAwait(false);
            else
                await _privateLive.ReportAsync(http, downstream, owner, item, session).ConfigureAwait(false);
            return;
        }
        var lab = http.RequestServices.GetRequiredService<PrivateNativeHls>();
        var jobs = http.RequestServices.GetRequiredService<ITranscodeManager>();
        if (owner == Guid.Empty || !await lab.MatchesJobAsync(owner, jobs.GetTranscodingJob(session),
                http.User.FindFirst("Jellyfin-DeviceId")?.Value, session, http.RequestAborted).ConfigureAwait(false))
        {
            Reject(http, logger);
            return;
        }
        await downstream(http).ConfigureAwait(false);
        if (http.Response.StatusCode is 200 or 204)
            await lab.CloseAsync(owner, http.RequestAborted).ConfigureAwait(false);
    }

    private static void Reject(HttpContext http, ILogger logger)
    {
        logger.LogInformation("Native playback laboratory: access refused");
        http.Response.Headers["X-Vivoapk-Playback-Guard"] = "denied";
        http.Response.Headers.CacheControl = "no-store";
        http.Response.StatusCode = StatusCodes.Status404NotFound;
        http.Response.ContentLength = 0;
    }
}
