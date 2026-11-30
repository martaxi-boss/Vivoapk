using System.Buffers.Binary;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;
using MediaBrowser.Controller.Entities;
using MediaBrowser.Model.Entities;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Native image references. The URL is only an in-process locator;
/// the real image URL is encrypted by the private backend.</summary>
internal static class VivoapkArtworkReference
{
    internal const string ReferenceKey = "VivoapkArtworkRef";
    internal const string PlatformKey = "VivoapkArtworkPlatform";
    internal const string Host = "vivoapk-artwork.invalid";
    private static readonly Regex Pattern = new(@"\Av1\.[0-9]{1,12}\.[A-Za-z0-9_-]+\z",
        RegexOptions.CultureInvariant | RegexOptions.NonBacktracking);
    internal static bool Valid(string? value) => value is { Length: > 0 and <= 5600 } && Pattern.IsMatch(value);
    internal static Dictionary<string, string> Metadata(string? reference, string platform)
        => Valid(reference) ? new() { [ReferenceKey] = reference!, [PlatformKey] = platform } : new();

    internal static bool TryRead(Dictionary<string, string> values, out string reference, out string platform)
    {
        reference = values.GetValueOrDefault(ReferenceKey) ?? string.Empty;
        platform = values.GetValueOrDefault(PlatformKey) ?? string.Empty;
        return Valid(reference) && platform is "android" or "android_tv" or "ios" or "windows" or "tizen" or "webos";
    }

    // Official image clients may carry the native tag instead of the API
    // token. Issue an unguessable tag only in an authorized item response.
    // It is valid only for this process, owner, item and current login snapshot.
    private static readonly byte[] TagKey = RandomNumberGenerator.GetBytes(32);
    internal static string AccessTag(Guid owner, Guid item, string snapshot)
        => Convert.ToHexString(HMACSHA256.HashData(TagKey,
            Encoding.UTF8.GetBytes(owner.ToString("N") + ":" + item.ToString("N") + ":" + snapshot))
            .AsSpan(0, 16)).ToLowerInvariant();

    internal static bool MatchesTag(string? supplied, Guid owner, Guid item, string snapshot)
        => supplied is { Length: 32 } && CryptographicOperations.FixedTimeEquals(
            Encoding.ASCII.GetBytes(supplied), Encoding.ASCII.GetBytes(AccessTag(owner, item, snapshot)));

    internal static string Locator(Guid item) => "https://" + Host + "/" + item.ToString("N");
    internal static bool IsLocator(string? value, Guid item)
        => string.Equals(value, Locator(item), StringComparison.Ordinal);
    internal static bool TryLocator(Uri uri, out Guid item)
    {
        item = Guid.Empty;
        return uri.IsAbsoluteUri && uri.Scheme == "https" && uri.Host == Host && uri.IsDefaultPort
            && uri.UserInfo.Length == 0 && uri.Query.Length == 0 && uri.Fragment.Length == 0
            && Guid.TryParseExact(uri.AbsolutePath.TrimStart('/'), "N", out item)
            && uri.AbsoluteUri == Locator(item);
    }

    internal static ItemImageInfo Image(Guid item, string reference)
    {
        // Use the native cache tag machinery with a stable, opaque revision.
        // Never disclose the encrypted reference itself as an image URL.
        var hash = SHA256.HashData(Encoding.UTF8.GetBytes(item.ToString("N") + reference));
        var ticks = BinaryPrimitives.ReadUInt64BigEndian(hash) % (ulong)TimeSpan.FromDays(36500).Ticks;
        return new ItemImageInfo { Path = Locator(item), Type = ImageType.Primary,
            DateModified = DateTime.UnixEpoch.AddTicks((long)ticks) };
    }
}
