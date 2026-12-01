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
                && imageType is ImageType type
                && (Microsoft.AspNetCore.Http.HttpMethods.IsGet(http.Request.Method)
                    || Microsoft.AspNetCore.Http.HttpMethods.IsHead(http.Request.Method))
                && library.GetItemById(imageId) is { } entity && VivoapkNativePresentation.IsManaged(entity))
            {
                // An invalid or foreign explicit credential must never fall
                // back to a tag. Tags support clients whose image GET has no
                // Authorization header, not clients presenting another identity.
                bool explicitCredentials = http.Request.Headers.Keys.Any(key =>
                    key.Equals("Authorization", StringComparison.OrdinalIgnoreCase)
                    || key.Equals("X-Emby-Authorization", StringComparison.OrdinalIgnoreCase)
                    || key.Equals("X-Emby-Token", StringComparison.OrdinalIgnoreCase)
                    || key.Equals("X-MediaBrowser-Token", StringComparison.OrdinalIgnoreCase))
                    || http.Request.Query.Keys.Any(key =>
                    new string(key.Where(char.IsAsciiLetterOrDigit).ToArray()).ToLowerInvariant()
                        is "apikey" or "accesstoken" or "token" or "xembytoken" or "xmediabrowsertoken");
                if (explicitCredentials)
                {
                    if (!NativePlaybackAuthorization.TryGetExplicitToken(http.Request, out var token))
                    { context.Result = new NotFoundResult(); return; }
                    var auth = await http.AuthenticateAsync().ConfigureAwait(false);
                    if (!auth.Succeeded || auth.Principal is null
                        || !string.Equals(auth.Principal.FindFirst("Jellyfin-Token")?.Value, token, StringComparison.Ordinal))
                    { context.Result = new NotFoundResult(); return; }
                    http.User = auth.Principal;
                    owner = NativePlaybackAuthorization.AuthenticatedOwner(http.User);
                    if (owner == Guid.Empty) { context.Result = new NotFoundResult(); return; }
                }
                var tag = context.ActionArguments.TryGetValue("tag", out var valueTag) ? valueTag as string : null;
                bool primary = type == ImageType.Primary &&
                    (!context.ActionArguments.TryGetValue("imageIndex", out var imageIndex)
                        || imageIndex is null || imageIndex is int index && index == 0);
                var admitted = presentation.AdmitArtwork(owner, imageId, primary ? tag : null,
                    !explicitCredentials && http.User.Identity?.IsAuthenticated != true);
                if (admitted == Guid.Empty) { context.Result = new NotFoundResult(); return; }
                // A native cache hit must not turn a private image into a
                // publicly cacheable asset. Apply even to already local art.
                http.Response.OnStarting(() =>
                {
                    http.Response.Headers.CacheControl = "private, no-store";
                    http.Response.Headers.Remove("Expires");
                    return Task.CompletedTask;
                });
                // Resolve pending source art once, into Jellyfin's own
                // image storage, before the stock controller tries its path.
                if (primary && presentation.IsPendingArtwork(entity)
                    && !await presentation.EnsureArtworkAsync(admitted, imageId, http.RequestAborted)
                        .ConfigureAwait(false))
                {
                    context.Result = new StatusCodeResult(503);
                    return;
                }
                await next();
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
                    // Only advertise an image to its authorized subscriber.
                    // A stored reference remains usable even if no native
                    // ImageInfo has been created yet. The stock image action
                    // saves the actual primary image before serving it.
                    if (item.ImageTags is { } tags
                        && (tags.ContainsKey(ImageType.Primary) || presentation.HasPendingArtwork(item.Id))
                        && presentation.ArtworkTag(owner, item.Id) is { } tag)
                        tags[ImageType.Primary] = tag;
                    if (item.SeriesId is Guid seriesId && (item.SeriesPrimaryImageTag is not null
                        || item.ImageTags is not null && presentation.HasPendingArtwork(seriesId))
                        && presentation.ArtworkTag(owner, seriesId) is { } seriesTag)
                        item.SeriesPrimaryImageTag = seriesTag;
                    if (item.ParentPrimaryImageItemId is Guid parentId && item.ParentPrimaryImageTag is not null
                        && presentation.ArtworkTag(owner, parentId) is { } parentTag)
                        item.ParentPrimaryImageTag = parentTag;
                    if (item.ChannelId is Guid channelId && (item.ChannelPrimaryImageTag is not null
                        || item.ImageTags is not null && presentation.HasPendingArtwork(channelId))
                        && presentation.ArtworkTag(owner, channelId) is { } channelTag)
                        item.ChannelPrimaryImageTag = channelTag;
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
        if (item.ProviderIds is { } ids && (ids.ContainsKey(VivoapkArtworkReference.ReferenceKey)
            || ids.ContainsKey(VivoapkArtworkReference.PlatformKey)))
            item.ProviderIds = ids.Where(entry => entry.Key != VivoapkArtworkReference.ReferenceKey
                && entry.Key != VivoapkArtworkReference.PlatformKey).ToDictionary();
        if (item.Tags is not { } tags || !tags.Contains(VivoapkNativePresentation.Marker, StringComparer.Ordinal)) return;
        item.Tags = tags.Where(tag => tag != VivoapkNativePresentation.Marker
            && !tag.StartsWith(VivoapkNativePresentation.SlotTagPrefix, StringComparison.Ordinal)).ToArray();
    }
}
