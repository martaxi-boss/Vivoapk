using MediaBrowser.Controller;
using MediaBrowser.Controller.Authentication;
using MediaBrowser.Controller.Channels;
using MediaBrowser.Controller.Plugins;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.AspNetCore.Hosting;
using MediaBrowser.Controller.Library;
using MediaBrowser.Controller.LiveTv;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

public sealed class ServiceRegistrator : IPluginServiceRegistrator
{
    public void RegisterServices(IServiceCollection services, IServerApplicationHost host)
    {
        services.AddHttpContextAccessor();
        services.AddSingleton<IStartupFilter, NativePlaybackFilter>();
        services.AddSingleton<PrivateNativeHls>(provider => NativePrivatePlaybackMode.CreateTransport(
            provider.GetRequiredService<ILogger<PrivateNativeHls>>()));
        services.AddSingleton<IAuthenticationProvider, MegaAuthenticationProvider>();
        var paths = services.LastOrDefault(d =>
            d.ServiceType == typeof(MediaBrowser.Common.Configuration.IApplicationPaths))
            ?.ImplementationInstance as MediaBrowser.Common.Configuration.IApplicationPaths;
        if (paths is not null && VivoapkNativePresentation.ConfigureFromHost(paths))
        {
            // Optional compatibility experiment on the original v12.4
            // runtime. Preserve the sole native manager and encoder.
            StockLiveWindowTranscodeManager.RegisterIfRequested(services);
            services.AddScoped<VivoapkNativeMetadataFilter>();
            services.AddSingleton<Microsoft.Extensions.Http.IHttpMessageHandlerBuilderFilter, VivoapkArtworkHttpFilter>();
            services.Configure<Microsoft.AspNetCore.Mvc.MvcOptions>(options =>
                options.Filters.AddService<VivoapkNativeMetadataFilter>());
            services.AddSingleton<ILiveTvService, VivoapkNativeLiveTvService>();
            services.AddSingleton<IMediaSourceProvider, VivoapkNativeTvSourceProvider>();
            services.AddSingleton<VivoapkNativePresentation>();
            services.AddSingleton<IHostedService>(provider => provider.GetRequiredService<VivoapkNativePresentation>());
        }
        // ChannelManager persists item IDs under a global ChannelId. Isolate
        // the channel itself, not merely its user-dependent cache key.
        for (int i = 0; i < VivoapkLivePreviewChannel.MaxChannels; i++)
        {
            var slot = i;
            foreach (var smartTv in new[] { false, true })
            {
                // Different authoritative provider origins require different
                // ChannelIds: Jellyfin globally caches callbacks by item ID.
                var family = smartTv;
                services.AddSingleton<IChannel>(provider =>
                    new VivoapkLivePreviewChannel(slot, family,
                        provider.GetRequiredService<Microsoft.AspNetCore.Http.IHttpContextAccessor>()));
            }
        }
    }
}
