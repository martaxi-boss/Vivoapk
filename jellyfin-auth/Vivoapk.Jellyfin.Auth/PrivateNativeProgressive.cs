using System.Globalization;
using System.Text.Json.Nodes;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.WebUtilities;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Opt-in policy for Jellyfin's own static remote video endpoint.
/// Finite media and continuous native Live TV MPEG-TS can use the same endpoint.
/// The source remains a private loopback lease. No provider or capability URL
/// is published, and native device-profile negotiation decides compatibility.</summary>
internal static class PrivateNativeProgressive
{
    internal static bool Enabled => NativePrivatePlaybackMode.Active
        && Plugin.Instance?.Configuration.NativeProgressivePlayback == true;

    internal static string? Container(string? value) => value?.ToLowerInvariant() switch
    {
        "mp4" or "mov" or "m4v" => "mp4",
        "mkv" or "matroska" => "mkv",
        "webm" => "webm",
        _ => null
    };

    // Do not infer direct compatibility from a filename or force a codec.
    // The original device-profile decision must still select DirectPlay.
    internal static string? PlaybackContainer(string? value, bool infinite)
        => infinite
            ? (value?.ToLowerInvariant() is "ts" or "mpegts" ? "ts" : null)
            : Container(value);

    // Only the already issued continuous private transport may be used for
    // raw Live TV. A private HLS playlist is not a continuous TS response.
    internal static bool IsContinuousTsSource(string? value)
    {
        if (!Uri.TryCreate(value, UriKind.Absolute, out var uri)
            || uri.Scheme != "http" || !uri.IsLoopback
            || !string.IsNullOrEmpty(uri.UserInfo) || !string.IsNullOrEmpty(uri.Query)
            || !string.IsNullOrEmpty(uri.Fragment))
            return false;
        var parts = uri.AbsolutePath.Split('/');
        return parts.Length == 4 && parts[0].Length == 0 && parts[1] == "vivoapk"
            && parts[2].Length == 48
            && parts[2].All(c => c is >= '0' and <= '9' or >= 'a' and <= 'f')
            && parts[3] == "stream.ts";
    }

    private static string? RouteContainer(string value)
        => value.Equals("ts", StringComparison.OrdinalIgnoreCase) ? "ts" : Container(value);

    internal static bool IsDirect(JsonNode node, Guid item)
        => item != Guid.Empty && node is JsonObject root
        && root["MediaSources"] is JsonArray sources && sources.Count == 1
        && sources[0] is JsonObject media
        && media["Id"] is JsonValue id && id.TryGetValue<string>(out var source)
        && Guid.TryParse(source, out var sourceId) && sourceId == item
        && media["SupportsDirectPlay"] is JsonValue direct && direct.TryGetValue<bool>(out var playable) && playable
        && media["IsInfiniteStream"] is JsonValue live && live.TryGetValue<bool>(out var infinite)
        && media["Container"] is JsonValue format && format.TryGetValue<string>(out var container)
        && PlaybackContainer(container, infinite) is not null;

    internal static void Constrain(JsonNode node, Guid item, string token, string device, string serverBase)
    {
        if (!IsDirect(node, item) || string.IsNullOrEmpty(token) || token.Length > 512
            || token.Any(c => char.IsControl(c) || char.IsWhiteSpace(c))
            || string.IsNullOrEmpty(device) || device.Length > 1024 || device.Any(char.IsControl)
            || node["PlaySessionId"] is not JsonValue value || !value.TryGetValue<string>(out var session)
            || !Guid.TryParse(session, out _))
            throw new InvalidOperationException("Invalid private progressive negotiation");
        if (!Uri.TryCreate(serverBase, UriKind.Absolute, out var origin)
            || origin.Scheme is not ("http" or "https") || !string.IsNullOrEmpty(origin.UserInfo)
            || !string.IsNullOrEmpty(origin.Query) || !string.IsNullOrEmpty(origin.Fragment))
            throw new InvalidOperationException("Invalid progressive server origin");
        var media = (JsonObject)node["MediaSources"]![0]!;
        if (media["Path"] is not null || media["EncoderPath"] is not null)
            throw new InvalidOperationException("Unexpected private progressive source location");
        // The standard URL contains only the normal client's authenticated
        // selectors. Its source is resolved again under the guarded scope.
        var route = QueryHelpers.AddQueryString(
            "/Videos/" + item.ToString("N", CultureInfo.InvariantCulture) + "/stream",
            new Dictionary<string, string?>
            {
                ["Static"] = "true", ["MediaSourceId"] = item.ToString("N", CultureInfo.InvariantCulture),
                ["PlaySessionId"] = session, ["DeviceId"] = device, ["ApiKey"] = token
            });
        media["DirectStreamUrl"] = route;
        // Official Web/TV clients use Path for a sole HTTP DirectPlay method;
        // their generic static-URL builder omits PlaySessionId. Project the
        // server-owned delivery source, never the external provider source.
        media["Path"] = origin.AbsoluteUri.TrimEnd('/') + route;
        media["IsRemote"] = false;
        media["SupportsDirectStream"] = false;
        media["SupportsTranscoding"] = false;
        media.Remove("TranscodingUrl");
    }

    internal static bool IsRoute(string[] parts)
        => parts.Length == 3 && parts[0].Equals("Videos", StringComparison.OrdinalIgnoreCase)
        && (parts[2].Equals("stream", StringComparison.OrdinalIgnoreCase)
            || (parts[2].StartsWith("stream.", StringComparison.OrdinalIgnoreCase)
                && RouteContainer(parts[2][7..]) is not null));

    internal static bool SelectorsMatch(HttpRequest request, string[] parts, Guid owner,
        Guid item, string device, string session, string container)
    {
        if (!IsRoute(parts) || !Guid.TryParse(parts[1], out var requestedItem) || requestedItem != item
            || (!HttpMethods.IsGet(request.Method) && !HttpMethods.IsHead(request.Method))
            || request.Query.Any(p => p.Value.Count != 1)
            || request.Query["Static"].Count != 1 || request.Query["Static"][0] != "true"
            || request.Query["PlaySessionId"].Count != 1 || request.Query["PlaySessionId"][0] != session
            || request.Query["DeviceId"].Count != 1 || request.Query["DeviceId"][0] != device
            || request.Query["MediaSourceId"].Count != 1
            || !Guid.TryParse(request.Query["MediaSourceId"][0], out var source) || source != item
            || request.Query["Params"].Any(v => !string.IsNullOrEmpty(v))
            || request.Query["LiveStreamId"].Any(v => !string.IsNullOrEmpty(v))
            || request.Query["UserId"].Any(v => !Guid.TryParse(v, out var id) || id != owner))
            return false;
        return parts[2].Equals("stream", StringComparison.OrdinalIgnoreCase)
            || RouteContainer(parts[2][7..]) == container;
    }
}
