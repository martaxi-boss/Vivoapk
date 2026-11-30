using System.Text.Json;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Parse only Jellyfin's QueueItem contract; visibility is checked
/// separately against the authenticated owner's native catalogue.</summary>
internal static class PrivateNativeReportQueue
{
    internal static IReadOnlyList<Guid> Read(JsonElement value)
    {
        if (value.ValueKind != JsonValueKind.Array || value.GetArrayLength() > 1000)
            throw new InvalidOperationException("Invalid native report queue");
        var items = new HashSet<Guid>();
        foreach (var entry in value.EnumerateArray())
        {
            if (entry.ValueKind != JsonValueKind.Object)
                throw new InvalidOperationException("Invalid native queue entry");
            var names = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
            var id = Guid.Empty;
            foreach (var property in entry.EnumerateObject())
            {
                if (!names.Add(property.Name))
                    throw new InvalidOperationException("Duplicate native queue field");
                if (property.Name.Equals("Id", StringComparison.OrdinalIgnoreCase))
                {
                    if (property.Value.ValueKind != JsonValueKind.String
                        || !Guid.TryParse(property.Value.GetString(), out id) || id == Guid.Empty)
                        throw new InvalidOperationException("Invalid native queue identity");
                }
                else if (property.Name.Equals("PlaylistItemId", StringComparison.OrdinalIgnoreCase))
                {
                    if (property.Value.ValueKind == JsonValueKind.Null) continue;
                    if (property.Value.ValueKind != JsonValueKind.String
                        || property.Value.GetString() is not string playlist
                        || playlist.Length > 512 || playlist.Any(char.IsControl))
                        throw new InvalidOperationException("Invalid native playlist identity");
                }
                else
                    throw new InvalidOperationException("Unsupported native queue field");
            }
            if (id == Guid.Empty)
                throw new InvalidOperationException("Missing native queue identity");
            items.Add(id);
        }
        return items.ToArray();
    }
}
