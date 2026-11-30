using Jellyfin.Data;
using MediaBrowser.Controller.Library;
using MediaBrowser.Model.Dto;
using MediaBrowser.Model.Querying;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.Filters;
using Microsoft.AspNetCore.Mvc.Controllers;
using MediaBrowser.Model.Entities;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>Keep server-only isolation tags out of subscriber detail labels.
/// Native entities, IDs and permission checks remain unchanged; administrators
/// retain the real tags in the metadata API for inspection and rollback.</summary>
public sealed class VivoapkNativeMetadataFilter(IUserManager users, VivoapkNativePresentation presentation)
    : IAsyncResultFilter, IAsyncActionFilter
{
    // Match original action descriptors rather than creating a parallel
    // endpoint. Only an authenticated subscriber requesting their own
    // series/season is admitted by EnsureSeriesAsync.
    public async Task OnActionExecutionAsync(ActionExecutingContext context, ActionExecutionDelegate next)
    {
        if (VivoapkNativePresentation.Enabled
            && context.ActionDescriptor is ControllerActionDescriptor action)
        {
            var owner = NativePlaybackAuthorization.AuthenticatedOwner(context.HttpContext.User);
            if (owner != Guid.Empty
                && (!context.ActionArguments.TryGetValue("userId", out var requested)
                    || requested is null || requested is Guid id && id == owner))
            {
                string? parameter = action.ControllerTypeInfo.FullName switch
                {
                    "Jellyfin.Api.Controllers.TvShowsController" when action.MethodInfo.Name is "GetSeasons" or "GetEpisodes" => "seriesId",
                    "Jellyfin.Api.Controllers.ItemsController" when action.MethodInfo.Name is "GetItems" or "GetItemsByUserIdLegacy" => "parentId",
                    _ => null
                };
                if (parameter is not null && context.ActionArguments.TryGetValue(parameter, out var value)
                    && value is Guid itemId && itemId != Guid.Empty)
                    await presentation.EnsureSeriesAsync(owner, itemId, context.HttpContext.RequestAborted)
                        .ConfigureAwait(false);
            }
        }
        await next();
    }

    public async Task OnResultExecutionAsync(ResultExecutingContext context, ResultExecutionDelegate next)
    {
        if (VivoapkNativePresentation.Enabled && context.Result is ObjectResult result)
        {
            var owner = NativePlaybackAuthorization.AuthenticatedOwner(context.HttpContext.User);
            var user = owner == Guid.Empty ? null : users.GetUserById(owner);
            if (user is not null && user.AuthenticationProviderId == typeof(MegaAuthenticationProvider).FullName
                && !user.HasPermission(Jellyfin.Database.Implementations.Enums.PermissionKind.IsAdministrator))
            {
                var queued = 0;
                void Prepare(BaseItemDto item)
                {
                    if (queued < 12 && (item.ImageTags is null || !item.ImageTags.ContainsKey(ImageType.Primary))
                        && item.Type is Jellyfin.Data.Enums.BaseItemKind.Movie or Jellyfin.Data.Enums.BaseItemKind.Series
                            or Jellyfin.Data.Enums.BaseItemKind.Episode or Jellyfin.Data.Enums.BaseItemKind.LiveTvChannel)
                    {
                        presentation.PrioritizeArtwork(owner, item.Id);
                        queued++;
                    }
                    Clean(item);
                }
                if (result.Value is BaseItemDto item) Prepare(item);
                else if (result.Value is QueryResult<BaseItemDto> query)
                    foreach (var entry in query.Items) Prepare(entry);
                else if (result.Value is IEnumerable<BaseItemDto> items)
                    foreach (var entry in items) Prepare(entry);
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
