using Microsoft.AspNetCore.Http;
using System.Text.RegularExpressions;
using Microsoft.Extensions.Logging;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Ordinary-plugin opt-in. Neither a fixture build nor a configuration
/// flag alone can enable private server playback. Host inputs are local
/// process configuration; no caller supplies a socket, executable or secret.</summary>
internal static class NativePrivatePlaybackMode
{
    private const string RunDirectory = "/srv/projects/Vivoapk/run";
    private static readonly object SourceScopeKey = new();
    private sealed record BoundLiveSource(Guid Item, string SourcePath, string Device, string Session);
    private sealed record SourceScope(Guid Owner, string ExternalId, bool NativeProjection,
        BoundLiveSource? BoundLive = null);

    private static bool HostOptIn =>
        Environment.GetEnvironmentVariable("VIVOAPK_NATIVE_PRIVATE_PLAYBACK") == "1";

    // If an operator turns off the plugin flag without removing the host
    // opt-in and restarting, keep the guard closed, never fall back to
    // credential-bearing direct source URLs.
    internal static bool Required => HostOptIn ||
        Plugin.Instance?.Configuration.NativePrivatePlayback == true;

    internal static bool Active => HostOptIn
        && StockLiveWindowTranscodeManager.Ready
        && Plugin.Instance?.Configuration is { Enabled: true, PilotLiveChannels: true,
            CategoryNavigation: true, NativePrivatePlayback: true }
        && TryHostPaths(out _, out _, out _);

    internal static bool FixturePrivate =>
#if VIVOAPK_NATIVE_PLAYBACK_LAB
        !Required && PrivateHlsNativeLab.Enabled;
#else
        false;
#endif

    internal static bool PrivateRoutes => Required || FixturePrivate;

    internal static bool IsAccountAllowed(string username) => Required
        ? Active : NativePlaybackLab.IsFixtureAccount(username);

    private static bool InRunDirectory(string path, string suffix)
    {
        if (!Path.IsPathFullyQualified(path) || !path.EndsWith(suffix, StringComparison.Ordinal))
            return false;
        return string.Equals(Path.GetDirectoryName(path), RunDirectory, StringComparison.Ordinal)
            && string.Equals(Path.GetFullPath(path), path, StringComparison.Ordinal);
    }

    private static bool TryHostPaths(out string socket, out string key, out string probe)
    {
        socket = Environment.GetEnvironmentVariable("VIVOAPK_PRIVATE_MEDIA_SOCKET")
            ?? MegaResolverClient.SocketPath;
        key = Environment.GetEnvironmentVariable("VIVOAPK_PRIVATE_MEDIA_KEY_FILE")
            ?? RunDirectory + "/private-media.key";
        probe = Environment.GetEnvironmentVariable("VIVOAPK_PRIVATE_FFPROBE") ?? "";
        try
        {
            return OperatingSystem.IsLinux() && InRunDirectory(socket, ".sock")
                && InRunDirectory(key, ".key") && Path.IsPathFullyQualified(probe)
                && Path.GetFileName(probe) == "ffprobe" && File.Exists(probe);
        }
        catch (Exception ex) when (ex is ArgumentException or IOException
            or UnauthorizedAccessException or NotSupportedException)
        {
            return false;
        }
    }

    internal static PrivateNativeHls CreateTransport(ILogger<PrivateNativeHls>? logger = null)
    {
#if VIVOAPK_NATIVE_PLAYBACK_LAB
        if (FixturePrivate)
            return PrivateHlsNativeLab.CreateTransport();
#endif
        // Lazy registration is harmless when disabled. A malformed host
        // configuration cannot reach this transport from a playback request.
        if (!TryHostPaths(out var socket, out var key, out _))
            return new PrivateNativeHls(MegaResolverClient.SocketPath, RunDirectory + "/private-media.key", logger);
        return new PrivateNativeHls(socket, key, logger);
    }

    internal static bool AllowsCacheKey(string? key)
    {
        if (key is null)
            return false;
        if (Required)
            return Active && Regex.IsMatch(key,
                @"\Aslot:[0-9]{1,3}:(?:general|tv):(?:live:[0-9]{1,64}:[0-9]{1,64}|vod:[0-9]{1,64}:[0-9]{1,64}:[a-z0-9]{1,12}|ep:[0-9]{1,64}:[0-9]{1,64}:[0-9]{1,64}:[a-z0-9]{1,12})\z",
                RegexOptions.CultureInvariant);
#if VIVOAPK_NATIVE_PLAYBACK_LAB
        return FixturePrivate && Regex.IsMatch(key, PrivateHlsNativeLab.FileEnabled
            ? @"\Aslot:[0-9]{1,3}:(?:general|tv):(?:vod:110:501:mp4|ep:220:601:701:mp4)\z"
            : @"\Aslot:[0-9]{1,3}:(?:general|tv):live:(?:10|20):42\z",
            RegexOptions.CultureInvariant);
#else
        return false;
#endif
    }

    internal static bool IsNativeProjection(HttpContext? http) =>
        http?.Items[SourceScopeKey] is SourceScope { NativeProjection: true };

    internal static void EnterSourceScope(HttpContext http, Guid owner, string externalId,
        bool nativeProjection = false) =>
        http.Items[SourceScopeKey] = new SourceScope(owner, externalId, nativeProjection);

    internal static void ExitSourceScope(HttpContext http) => http.Items.Remove(SourceScopeKey);

    // Called only inside the authenticated media handler, after exact
    // owner/item/device/session binding and admission have been checked.
    // The path comes from the server's own negotiated lease, never the request.
    internal static bool EnterBoundLiveSourceScope(HttpContext http, Guid owner,
        Guid item, string sourcePath, string device, string session)
    {
        if (item == Guid.Empty || string.IsNullOrEmpty(sourcePath)
            || string.IsNullOrEmpty(device) || !Guid.TryParse(session, out _)
            || http.Items[SourceScopeKey] is not SourceScope { NativeProjection: true } scope
            || !CanBind(http, owner, scope.ExternalId))
            return false;
        http.Items[SourceScopeKey] = scope with { BoundLive = new BoundLiveSource(item, sourcePath, device, session) };
        return true;
    }

    internal static bool IsBoundLiveSourceScope(HttpContext? http) =>
        http?.Items[SourceScopeKey] is SourceScope { BoundLive: not null };

    internal static string? BoundLiveSourcePath(HttpContext? http, Guid owner, Guid item,
        string? externalId)
        => http?.Items[SourceScopeKey] is SourceScope { BoundLive: { } bound }
            && bound.Item == item && externalId is not null && CanBind(http, owner, externalId)
            ? bound.SourcePath : null;

    internal static bool MatchesBoundLiveEncoder(HttpContext? http, Guid owner, Guid item,
        string? sourcePath, string? device, string? session)
        => http?.Items[SourceScopeKey] is SourceScope { BoundLive: { } bound } scope
            && bound.Item == item && string.Equals(bound.SourcePath, sourcePath, StringComparison.Ordinal)
            && string.Equals(bound.Device, device, StringComparison.Ordinal)
            && string.Equals(bound.Session, session, StringComparison.OrdinalIgnoreCase)
            && CanBind(http, owner, scope.ExternalId);

    internal static bool CanBind(HttpContext? http, Guid owner, string externalId) =>
        Active && http is not null && NativePlaybackAuthorization.AuthenticatedOwner(http.User) == owner
        && http.Items.TryGetValue(SourceScopeKey, out var value) && value is SourceScope scope
        && scope.Owner == owner && scope.ExternalId == externalId;

    internal static async Task<MediaBrowser.Model.Dto.MediaSourceInfo?> CreateSourceAsync(
        PrivateNativeHls transport, Guid owner, string token, string category, string asset,
        string platform, string kind, string? series, CancellationToken ct, bool nativeProjection = false)
    {
        if (!Active || !TryHostPaths(out _, out _, out var executable))
            return null;
        var source = await transport.BindProbedSourceAsync(owner, token, category, asset,
            platform, executable, ct, kind, series).ConfigureAwait(false);
        if (source is not null)
        {
            // Advertise the actual source to the stock profile selector.
            // Original continuous TS is eligible for the very same native
            // static remote endpoint as finite media. Only the authenticated
            // native Live TV projection may advertise this capability.
            // Preserve guarded native HLS for clients that cannot DirectPlay.
            source.SupportsDirectStream = false;
            source.SupportsDirectPlay = PrivateNativeProgressive.Enabled
                && (kind == "live"
                    ? nativeProjection && source.IsInfiniteStream
                        && PrivateNativeProgressive.PlaybackContainer(source.Container, true) is not null
                        && PrivateNativeProgressive.IsContinuousTsSource(source.Path)
                    : !source.IsInfiniteStream
                        && PrivateNativeProgressive.PlaybackContainer(source.Container, false) is not null);
        }
        return source;
    }
}
