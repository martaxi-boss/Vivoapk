using Jellyfin.Data;
using MediaBrowser.Controller.Library;
using MediaBrowser.Model.Dto;
using MediaBrowser.Model.Querying;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.Filters;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Keep server-only isolation tags out of subscriber detail labels.
/// Native entities, IDs and permission checks remain unchanged; administrators
/// retain the real tags in the metadata API for inspection and rollback.</summary>
public sealed class VivoapkNativeMetadataFilter(IUserManager users) : IAsyncResultFilter
{
    public async Task OnResultExecutionAsync(ResultExecutingContext context, ResultExecutionDelegate next)
    {
        if (VivoapkNativePresentation.Enabled && context.Result is ObjectResult result)
        {
            var owner = NativePlaybackAuthorization.AuthenticatedOwner(context.HttpContext.User);
            var user = owner == Guid.Empty ? null : users.GetUserById(owner);
            if (user is not null && user.AuthenticationProviderId == typeof(MegaAuthenticationProvider).FullName
                && !user.HasPermission(Jellyfin.Database.Implementations.Enums.PermissionKind.IsAdministrator))
            {
                if (result.Value is BaseItemDto item) Clean(item);
                else if (result.Value is QueryResult<BaseItemDto> query)
                    foreach (var entry in query.Items) Clean(entry);
                else if (result.Value is IEnumerable<BaseItemDto> items)
                    foreach (var entry in items) Clean(entry);
            }
        }
        await next();
    }

    private static void Clean(BaseItemDto item)
    {
        if (item.Tags is not { } tags || !tags.Contains(VivoapkNativePresentation.Marker, StringComparer.Ordinal)) return;
        item.Tags = tags.Where(tag => tag != VivoapkNativePresentation.Marker
            && !tag.StartsWith(VivoapkNativePresentation.SlotTagPrefix, StringComparison.Ordinal)).ToArray();
    }
}
