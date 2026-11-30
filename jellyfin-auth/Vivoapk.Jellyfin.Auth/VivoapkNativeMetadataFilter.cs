using Jellyfin.Data;
using MediaBrowser.Controller.Library;
using Microsoft.AspNetCore.Authentication;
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
public sealed class VivoapkNativeMetadataFilter(IUserManager users, ILibraryManager library,
    VivoapkNativePresentation presentation)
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
            var http = context.HttpContext;
            var owner = NativePlaybackAuthorization.AuthenticatedOwner(http.User);
            if (action.ControllerTypeInfo.FullName == "Jellyfin.Api.Controllers.ImageController"
                && context.ActionArguments.TryGetValue("itemId", out var imageItem)
                && imageItem is Guid imageId
                && context.ActionArguments.TryGetValue("imageType", out var imageType)
                && imageType is ImageType.Primary
                && library.GetItemById(imageId) is { } entity && presentation.IsPendingArtwork(entity))
            {
                if (owner == Guid.Empty && NativePlaybackAuthorization.TryGetExplicitToken(http.Request, out _))
                {
                    var auth = await http.AuthenticateAsync().ConfigureAwait(false);
                    if (auth.Succeeded && auth.Principal is not null)
                    {
                        http.User = auth.Principal;
                        owner = NativePlaybackAuthorization.AuthenticatedOwner(http.User);
                    }
                    else { context.Result = new NotFoundResult(); return; }
                }
                var tag = context.ActionArguments.TryGetValue("tag", out var valueTag) ? valueTag as string : null;
                var admitted = presentation.AdmitArtwork(owner, imageId, tag,
                    http.User.Identity?.IsAuthenticated != true);
                if (admitted == Guid.Empty) { context.Result = new NotFoundResult(); return; }
                http.Items[VivoapkArtworkHttpFilter.ScopeKey] = new VivoapkArtworkScope(admitted, imageId);
                try { await next(); }
                finally { http.Items.Remove(VivoapkArtworkHttpFilter.ScopeKey); }
                return;
            }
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
                void Prepare(BaseItemDto item)
                {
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
        item.ProviderIds?.Remove(VivoapkArtworkReference.ReferenceKey);
        item.ProviderIds?.Remove(VivoapkArtworkReference.PlatformKey);
        if (item.Tags is not { } tags || !tags.Contains(VivoapkNativePresentation.Marker, StringComparer.Ordinal)) return;
        item.Tags = tags.Where(tag => tag != VivoapkNativePresentation.Marker
            && !tag.StartsWith(VivoapkNativePresentation.SlotTagPrefix, StringComparison.Ordinal)).ToArray();
    }
}
