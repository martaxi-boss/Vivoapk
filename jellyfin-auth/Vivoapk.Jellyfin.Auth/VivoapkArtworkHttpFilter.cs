using System.Net;
using System.Net.Http.Headers;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Http;

namespace Jellyfin.Plugin.VivoapkMegaAuth;

internal sealed record VivoapkArtworkScope(Guid Owner, Guid Item);

/// <summary>Adapt only the reserved native image locator to the existing Unix
/// socket. No listener, public route, DNS query or image cache is added.</summary>
public sealed class VivoapkArtworkHttpFilter(IHttpContextAccessor context) : IHttpMessageHandlerBuilderFilter
{
    internal static readonly object ScopeKey = new();

    public Action<HttpMessageHandlerBuilder> Configure(Action<HttpMessageHandlerBuilder> next)
        => builder =>
        {
            next(builder);
            // The handler leaves every ordinary Jellyfin HTTP request intact.
            builder.AdditionalHandlers.Insert(0, new LocatorHandler(context));
        };

    private sealed class LocatorHandler(IHttpContextAccessor accessor) : DelegatingHandler
    {
        protected override async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken ct)
        {
            if (request.RequestUri is not { } uri || uri.Host != VivoapkArtworkReference.Host)
                return await base.SendAsync(request, ct).ConfigureAwait(false);
            // Never send the reserved address to DNS. Bulk native refreshes
            // receive a transient failure, not a provider request or deletion.
            var http = accessor.HttpContext;
            if (request.Method != HttpMethod.Get || !VivoapkArtworkReference.TryLocator(uri, out var item)
                || http is null || !http.Items.TryGetValue(ScopeKey, out var value)
                || value is not VivoapkArtworkScope scope || scope.Item != item)
                return new HttpResponseMessage(HttpStatusCode.ServiceUnavailable);
            var presentation = http.RequestServices.GetRequiredService<VivoapkNativePresentation>();
            var bytes = await presentation.ResolveArtworkAsync(scope.Owner, item, ct).ConfigureAwait(false);
            if (bytes is null || bytes.Length > 2 * 1024 * 1024)
                return new HttpResponseMessage(HttpStatusCode.ServiceUnavailable);
            var mime = bytes.AsSpan().StartsWith(new byte[] { 137, 80, 78, 71, 13, 10, 26, 10 }) ? "image/png"
                : bytes.AsSpan().StartsWith(new byte[] { 255, 216, 255 }) ? "image/jpeg"
                : bytes.Length >= 12 && bytes.AsSpan(0, 4).SequenceEqual("RIFF"u8)
                    && bytes.AsSpan(8, 4).SequenceEqual("WEBP"u8) ? "image/webp" : null;
            if (mime is null) return new HttpResponseMessage(HttpStatusCode.ServiceUnavailable);
            var response = new HttpResponseMessage(HttpStatusCode.OK) { Content = new ByteArrayContent(bytes) };
            response.Content.Headers.ContentType = new MediaTypeHeaderValue(mime);
            return response;
        }
    }
}
