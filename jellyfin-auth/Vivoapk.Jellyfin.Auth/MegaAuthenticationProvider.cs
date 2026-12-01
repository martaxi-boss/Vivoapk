using System.Security.Cryptography;
using Jellyfin.Data;
using Jellyfin.Database.Implementations.Entities;
using Jellyfin.Database.Implementations.Enums;
using MediaBrowser.Common;
using MediaBrowser.Common.Configuration;
using MediaBrowser.Controller.Authentication;
using MediaBrowser.Controller.Library;
using MediaBrowser.Model.Cryptography;
using Microsoft.Extensions.Logging;
using Microsoft.AspNetCore.Http;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

/// <summary>
/// Validates the existing Mega username/password without creating a second client credential.
/// A successful upstream login creates a restricted Jellyfin identity only if required.
/// </summary>
public sealed class MegaAuthenticationProvider : IAuthenticationProvider, IRequiresResolvedUser
{
    private readonly IApplicationHost _appHost;
    private readonly ICryptoProvider _cryptoProvider;
    private readonly IApplicationPaths _appPaths;
    private readonly ILogger<MegaAuthenticationProvider> _logger;
    private readonly IHttpContextAccessor _httpContextAccessor;
    private readonly MegaResolverClient _resolver = new();

    public MegaAuthenticationProvider(
        IApplicationHost appHost,
        ICryptoProvider cryptoProvider,
        IApplicationPaths appPaths,
        ILogger<MegaAuthenticationProvider> logger,
        IHttpContextAccessor httpContextAccessor)
    {
        _appHost = appHost;
        _cryptoProvider = cryptoProvider;
        _appPaths = appPaths;
        _logger = logger;
        _httpContextAccessor = httpContextAccessor;
    }

    public string Name => "VivoAPK Mega OTT";

    public bool IsEnabled => Plugin.Instance?.Configuration.Enabled == true;

    public Task<ProviderAuthenticationResult> Authenticate(string username, string password)
        => Authenticate(username, password, null);

    public async Task<ProviderAuthenticationResult> Authenticate(
        string username, string password, User? resolvedUser)
    {
        if (!IsEnabled || string.IsNullOrWhiteSpace(username) || string.IsNullOrWhiteSpace(password))
            throw new AuthenticationException("Invalid username or password.");

        var users = _appHost.Resolve<IUserManager>();
        User? user = resolvedUser ?? users.GetUserByName(username);
        var providerId = GetType().FullName!;

        // Never take over Jellyfin admin/local accounts or identities of another plugin.
        if (user != null && !string.Equals(
            user.AuthenticationProviderId, providerId, StringComparison.Ordinal))
            throw new AuthenticationException("Invalid username or password.");

        // Jellyfin usernames compare case-insensitively. Keep the stored canonical name.
        var canonicalUsername = user?.Username ?? username;
        // Standard Jellyfin sign-in: choose the provider DNS without another prompt.
        var headers = _httpContextAccessor.HttpContext?.Request.Headers;
        var platform = JellyfinClientPlatformDetector.FromHeaders(
            headers is null ? null : string.Concat(
                headers["X-Emby-Authorization"].ToString(), " ",
                headers["Authorization"].ToString()),
            headers is null ? null : headers["User-Agent"].ToString());
        var verified = await _resolver.ResolveAsync(
            canonicalUsername, password, platform: platform).ConfigureAwait(false);
        if (verified is null)
            throw new AuthenticationException("Invalid username or password.");
        if (NativePrivatePlaybackMode.Required &&
            (!NativePrivatePlaybackMode.Active || string.IsNullOrEmpty(verified.SessionToken)
                || string.IsNullOrEmpty(verified.Origin) || verified.ExpiresAt is null
                || verified.ExpiresAt <= DateTimeOffset.UtcNow))
        {
            _logger.LogWarning("VIVOAPK_NATIVE_LOGIN_REFUSED stage=private_transport");
            throw new AuthenticationException("Subscription catalogue temporarily unavailable.");
        }

        if (user == null)
        {
            user = await users.CreateUserAsync(canonicalUsername).ConfigureAwait(false);
            user.AuthenticationProviderId = providerId;
            user.PasswordResetProviderId = providerId;
            // Do not leave a usable Jellyfin-local password on the generated account.
            user.Password = _cryptoProvider.CreatePasswordHash(
                Convert.ToBase64String(RandomNumberGenerator.GetBytes(64))).ToString();
            user.SetPermission(PermissionKind.IsAdministrator, false);
            user.SetPermission(PermissionKind.EnableAllFolders, false);
            await users.UpdateUserAsync(user).ConfigureAwait(false);
            // Do not log usernames, upstream URLs, or authentication material.
            _logger.LogInformation("Created restricted VivoAPK Jellyfin identity.");
        }

        // Normal opt-in is separate from synthetic lab compilation.
        var serverPlayback = NativePrivatePlaybackMode.Required
            ? NativePrivatePlaybackMode.Active
            : NativePlaybackLab.Enabled && NativePlaybackLab.IsFixtureAccount(canonicalUsername);
        var mediaPolicyChanged = false;
        foreach (var permission in new[] {
            PermissionKind.EnablePlaybackRemuxing,
            PermissionKind.EnableVideoPlaybackTranscoding,
            PermissionKind.EnableAudioPlaybackTranscoding })
        {
            if (user.HasPermission(permission) != serverPlayback)
            {
                user.SetPermission(permission, serverPlayback);
                mediaPolicyChanged = true;
            }
        }
        if (user.HasPermission(PermissionKind.ForceRemoteSourceTranscoding))
        {
            user.SetPermission(PermissionKind.ForceRemoteSourceTranscoding, false);
            mediaPolicyChanged = true;
        }
        // Without a private library, Jellyfin's default download/share
        // permissions could let a client ask the VPS to fetch remote media.
        // The product contract permits only direct provider playback.
        if (user.HasPermission(PermissionKind.EnableContentDownloading))
        {
            user.SetPermission(PermissionKind.EnableContentDownloading, false);
            mediaPolicyChanged = true;
        }
        if (user.HasPermission(PermissionKind.EnablePublicSharing))
        {
            user.SetPermission(PermissionKind.EnablePublicSharing, false);
            mediaPolicyChanged = true;
        }
        if (mediaPolicyChanged)
            await users.UpdateUserAsync(user).ConfigureAwait(false);

        // Optional private library creation is gated independently from Mega authentication.
        // A failed provision fails this login closed; other users and libraries are not changed.
        if (Plugin.Instance?.Configuration.ProvisionPrivateLibraries == true && !VivoapkNativePresentation.Enabled)
        {
            await VivoapkPrivateLibraryProvisioner.EnsureAsync(
                user, users, _appHost.Resolve<ILibraryManager>(), _appPaths
            ).ConfigureAwait(false);
        }

        // Experimental per-subscriber channel: metadata from the private backend,
        // direct provider source only when the owner explicitly requests playback.
        // Never creates a shared Live TV tuner or stores media passwords on disk.
        if (Plugin.Instance?.Configuration.PilotLiveChannels == true)
        {
            var categoryNavigation = Plugin.Instance.Configuration.CategoryNavigation;
            var fullLive = !categoryNavigation && Plugin.Instance.Configuration.FullLiveCatalog;
            IReadOnlyList<MegaPreviewEntry>? preview;
            IReadOnlyList<MegaPreviewEntry>? movies = null;
            IReadOnlyList<MegaPreviewEntry>? series = null;
            if (categoryNavigation)
            {
                // All three calls use the existing, private JWT-bound category
                // endpoints; no provider-global list and no new client fields.
                var liveTask = _resolver.CategoriesAsync(
                    verified.SessionToken, platform: platform, kind: "live");
                var movieTask = _resolver.CategoriesAsync(
                    verified.SessionToken, platform: platform, kind: "vod");
                var seriesTask = _resolver.CategoriesAsync(
                    verified.SessionToken, platform: platform, kind: "series");
                await Task.WhenAll(liveTask, movieTask, seriesTask).ConfigureAwait(false);
                preview = liveTask.Result;
                movies = movieTask.Result;
                series = seriesTask.Result;
                // Null means denial/unavailable, not an empty authorized category.
                // Never replace a complete snapshot with a partial response.
                if (VivoapkNativePresentation.Enabled &&
                    (preview is null || movies is null || series is null))
                {
                    _logger.LogWarning("VIVOAPK_NATIVE_LOGIN_REFUSED stage=incomplete_catalogue");
                    throw new AuthenticationException("Subscription catalogue temporarily unavailable.");
                }
            }
            else
            {
                preview = fullLive
                    ? await _resolver.FullLiveAsync(verified.SessionToken, platform: platform).ConfigureAwait(false)
                    : await _resolver.PreviewAsync(verified.SessionToken, platform: platform).ConfigureAwait(false);
            }
            int? subscriberSlot = preview is null && movies is null && series is null ? null :
                VivoapkLivePreviewChannel.Stage(
                    user.Id, preview ?? Array.Empty<MegaPreviewEntry>(),
                    verified.Origin, canonicalUsername, password,
                    fullLive: fullLive, categoryNavigation: categoryNavigation,
                    sessionToken: verified.SessionToken, platform: platform,
                    movieCategories: movies, seriesCategories: series, sessionExpiresAt: verified.ExpiresAt);
            if (VivoapkNativePresentation.Enabled && subscriberSlot is null)
            {
                _logger.LogWarning("VIVOAPK_NATIVE_LOGIN_REFUSED stage=snapshot_admission");
                throw new AuthenticationException("Subscription catalogue temporarily unavailable.");
            }
            if (subscriberSlot is int slot)
            {
                var library = _appHost.Resolve<ILibraryManager>();
                // Both channel families are authorized for this identity.
                // IsEnabledFor exposes only the caller's real client family,
                // preserving sessions on other devices when the same user logs in.
                var channelIds = new[] { false, true }
                    .Select(tv => library.GetNewItemId(
                        "Channel " + VivoapkLivePreviewChannel.ChannelNameFor(slot, tv),
                        typeof(MediaBrowser.Controller.Channels.Channel)))
                    .ToArray();
                user.SetPermission(PermissionKind.EnableAllChannels, false);
                user.SetPreference(PreferenceKind.EnabledChannels, channelIds);
                if (VivoapkNativePresentation.Enabled)
                    VivoapkNativePresentation.ApplyIsolationPolicy(user, slot);
                await users.UpdateUserAsync(user).ConfigureAwait(false);
                if (VivoapkNativePresentation.Enabled)
                {
                    // Materialize the source channel while the authenticating
                    // client's real DNS-family headers are still in scope.
                    await _appHost.Resolve<MediaBrowser.Controller.Channels.IChannelManager>()
                        .GetChannelsInternalAsync(new MediaBrowser.Model.Channels.ChannelQuery
                            { UserId = user.Id }).ConfigureAwait(false);
                    _appHost.Resolve<VivoapkNativePresentation>().Enqueue(user.Id);
                }
            }
        }

        return new ProviderAuthenticationResult { Username = canonicalUsername };
    }

    public Task ChangePassword(User user, string newPassword)
        => throw new NotSupportedException("Mega OTT manages subscription passwords.");
}
