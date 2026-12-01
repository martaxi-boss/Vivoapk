using Microsoft.AspNetCore.Http;
using System.Net;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Reflection;
using System.Reflection.Metadata;
using System.Reflection.PortableExecutable;
using Jellyfin.Plugin.VivoapkMegaAuth;

// Official QueueItem reports contain IDs, never embedded item/source objects.
{
    var type = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.PrivateNativeReportQueue", true)!;
    var read = type.GetMethod("Read", BindingFlags.NonPublic | BindingFlags.Static)!;
    var id = Guid.NewGuid().ToString("N");
    IReadOnlyList<Guid> Parse(string json)
    {
        using var document = JsonDocument.Parse(json);
        return (IReadOnlyList<Guid>)read.Invoke(null, new object[] { document.RootElement })!;
    }
    if (Parse("[]").Count != 0 || Parse("[{\"Id\":\"" + id + "\",\"PlaylistItemId\":\"entry-a\"}]").Single() != Guid.Parse(id))
        throw new InvalidOperationException("Official native queue rejected");
    foreach (var invalid in new[] {
        "{}", "[1]", "[{}]", "[{\"Id\":null}]", "[{\"Id\":\"not-a-guid\"}]",
        "[{\"Id\":\"" + id + "\",\"id\":\"" + id + "\"}]",
        "[{\"Id\":\"" + id + "\",\"Path\":\"https://untrusted.invalid/source\"}]",
        "[{\"Id\":\"" + id + "\",\"ServerId\":\"other-server\"}]",
        "[{\"Id\":\"" + id + "\",\"PlaylistItemId\":7}]",
        JsonSerializer.Serialize(Enumerable.Repeat(new { Id = id }, 1001)) })
    {
        try { Parse(invalid); throw new Exception("Unsafe native queue accepted"); }
        catch (TargetInvocationException error) when (error.InnerException is InvalidOperationException) { }
    }
    Console.WriteLine("VIVOAPK_NATIVE_QUEUE_BOUNDED_IDENTITIES=PASS");
}

// The experimental native original-byte route is off by default and can
// advertise only a profile-approved finite source with exact selectors.
{
    if (new PluginConfiguration().NativeProgressivePlayback)
        throw new InvalidOperationException("Progressive trial enabled by default");
    var type = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.PrivateNativeProgressive", true)!;
    var direct = type.GetMethod("IsDirect", BindingFlags.NonPublic | BindingFlags.Static)!;
    var constrain = type.GetMethod("Constrain", BindingFlags.NonPublic | BindingFlags.Static)!;
    var selectors = type.GetMethod("SelectorsMatch", BindingFlags.NonPublic | BindingFlags.Static)!;
    var item = Guid.NewGuid(); var owner = Guid.NewGuid(); var session = Guid.NewGuid().ToString("N");
    JsonNode Make(bool playable = true, bool live = false, string format = "mkv") => JsonNode.Parse(
        JsonSerializer.Serialize(new { PlaySessionId = session, MediaSources = new[] {
            new { Id = item.ToString("N"), SupportsDirectPlay = playable,
                IsInfiniteStream = live, Container = format } } }))!;
    foreach (var refused in new[] { Make(false), Make(live: true), Make(format: "mpegts"), Make(format: "file:///private") })
        if ((bool)direct.Invoke(null, new object[] { refused, item })!)
            throw new InvalidOperationException("Unsafe progressive source accepted");
    var node = Make();
    if ((bool)direct.Invoke(null, new object[] { node, Guid.NewGuid() })!)
        throw new InvalidOperationException("Progressive source selected another item");
    constrain.Invoke(null, new object[] { node, item, "synthetic-client-token", "device-a", "https://jellyfin.example/base" });
    var route = node["MediaSources"]![0]!["DirectStreamUrl"]!.GetValue<string>();
    var delivery = node["MediaSources"]![0]!;
    if (delivery["Path"]!.GetValue<string>() != "https://jellyfin.example/base" + route
        || delivery["IsRemote"]!.GetValue<bool>() || delivery["SupportsDirectStream"]!.GetValue<bool>()
        || delivery["SupportsTranscoding"]!.GetValue<bool>())
        throw new InvalidOperationException("Native client proxy delivery projection is inconsistent");
    var split = route.Split('?', 2);
    var context = new DefaultHttpContext(); context.Request.Method = "GET";
    context.Request.Path = split[0]; context.Request.QueryString = new QueryString("?" + split[1]);
    var parts = split[0].Split('/', StringSplitOptions.RemoveEmptyEntries);
    bool Allowed() => (bool)selectors.Invoke(null, new object[] {
        context.Request, parts, owner, item, "device-a", session, "mkv" })!;
    if (!Allowed() || !route.StartsWith("/Videos/", StringComparison.Ordinal)
        || route.Contains("127.0.0.1", StringComparison.Ordinal) || route.Contains("/vivoapk/", StringComparison.Ordinal))
        throw new InvalidOperationException("Progressive source location leaked or route mismatched");
    var original = context.Request.QueryString;
    foreach (var extra in new[] { "&Static=false", "&MediaSourceId=" + Guid.NewGuid(),
        "&DeviceId=device-b", "&PlaySessionId=" + Guid.NewGuid(),
        "&UserId=" + Guid.NewGuid(), "&Params=encoded", "&LiveStreamId=other" })
    {
        context.Request.QueryString = new QueryString(original.Value + extra);
        if (Allowed()) throw new InvalidOperationException("Progressive selector substitution accepted");
    }
    context.Request.QueryString = original;
    context.Request.Method = "POST";
    if (Allowed()) throw new InvalidOperationException("Progressive media POST accepted");
    var leaked = Make(); leaked["MediaSources"]![0]!["Path"] = "https://provider.example/private";
    try
    {
        constrain.Invoke(null, new object[] { leaked, item, "synthetic-client-token", "device-a", "https://jellyfin.example" });
        throw new InvalidOperationException("Unexpected progressive source path accepted");
    }
    catch (TargetInvocationException error) when (error.InnerException is InvalidOperationException) { }
}

// Native artwork references do not require a separate image download queue.
{
    var type = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.VivoapkNativePresentation", true)!;
    var cursor = type.GetNestedType("SyncCursor", BindingFlags.NonPublic)!;
    if (cursor.GetField("VisibleEnrichment") is not null || cursor.GetField("EpisodeEnrichment") is not null)
        throw new InvalidOperationException("Obsolete eager artwork queues remain");
    var instance = Activator.CreateInstance(cursor,
        BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic, null,
        new object[] { "synthetic-snapshot", Guid.NewGuid(), Guid.NewGuid() }, null)!;
    var priority = (Queue<Guid>)cursor.GetField("PriorityEnrichment")!.GetValue(instance)!;
    var details = (Queue<Guid>)cursor.GetField("Enrichment")!.GetValue(instance)!;
    priority.Enqueue(Guid.NewGuid()); details.Enqueue(Guid.NewGuid());
    var next = cursor.GetMethod("NextEnrichmentQueue")!;
    var first = (Queue<Guid>)next.Invoke(instance, null)!;
    first.Dequeue();
    if (((Queue<Guid>)next.Invoke(instance, null)!).Count != 1)
        throw new InvalidOperationException("Native guide/details queue lost remaining work");
    var work = (Queue<string>)cursor.GetField("Work")!.GetValue(instance)!;
    work.Enqueue("vod");
    priority.Enqueue(Guid.NewGuid());
    var primary = cursor.GetProperty("RunPrimary")!;
    var turn = cursor.GetField("EnrichmentTurn")!;
    if (!(bool)primary.GetValue(instance)!)
        throw new InvalidOperationException("Primary catalogue work was not scheduled");
    turn.SetValue(instance, true);
    if ((bool)primary.GetValue(instance)!)
        throw new InvalidOperationException("Unfinished root starves committed guide/image work");
    turn.SetValue(instance, false);
    if (!(bool)primary.GetValue(instance)!)
        throw new InvalidOperationException("Enrichment starves primary catalogue work");
    var locator = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.VivoapkArtworkReference", true)!;
    var valid = locator.GetMethod("Valid", BindingFlags.Static | BindingFlags.NonPublic)!;
    if (!(bool)valid.Invoke(null, new object[] { "v1.12345.ABCdef_123-xyz" })!
        || (bool)valid.Invoke(null, new object[] { "https://upstream.example/private" })!)
        throw new InvalidOperationException("Artwork reference validation mismatch");
    var access = locator.GetMethod("AccessTag", BindingFlags.Static | BindingFlags.NonPublic)!;
    var matches = locator.GetMethod("MatchesTag", BindingFlags.Static | BindingFlags.NonPublic)!;
    var owner = Guid.NewGuid(); var item = Guid.NewGuid(); const string snapshot = "fixture-login";
    var tag = (string)access.Invoke(null, new object[] { owner, item, snapshot })!;
    bool Admit(string value, Guid o, Guid i, string s) =>
        (bool)matches.Invoke(null, new object[] { value, o, i, s })!;
    if (tag.Length != 32 || !Admit(tag, owner, item, snapshot)
        || Admit(tag, Guid.NewGuid(), item, snapshot) || Admit(tag, owner, Guid.NewGuid(), snapshot)
        || Admit(tag, owner, item, "different-login") || Admit(new string('0', 32), owner, item, snapshot))
        throw new InvalidOperationException("Artwork tags are not isolated by login, owner and item");
}

// Regression: a live TS probe may report only the audio bit_rate. Its actual
// video packets must determine the channel rate rather than selecting 234p.
{
    var probeType = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.PrivateMediaProbe", true)!;
    var probeParse = probeType.GetMethod("Parse", BindingFlags.NonPublic | BindingFlags.Static)!;
    var probeFixture = new
    {
        format = new { format_name = "mpegts" },
        streams = new object[]
        {
            new { index = 0, codec_type = "video", codec_name = "h264", width = 1280,
                height = 720, avg_frame_rate = "25/1", profile = "High", level = 40 },
            new { index = 1, codec_type = "audio", codec_name = "aac", channels = 2,
                sample_rate = "48000", bit_rate = "160000", profile = "LC" },
        },
        packets = new object[]
        {
            new { stream_index = 0, size = "10000", pts_time = "0.00", duration_time = "0.04" },
            new { stream_index = 0, size = "10000", pts_time = "0.04", duration_time = "0.04" },
            new { stream_index = 0, size = "10000", pts_time = "0.08", duration_time = "0.04" },
            new { stream_index = 1, size = "480", pts_time = "0.000", duration_time = "0.024" },
            new { stream_index = 1, size = "480", pts_time = "0.024", duration_time = "0.024" },
            new { stream_index = 1, size = "480", pts_time = "0.048", duration_time = "0.024" },
            new { stream_index = 1, size = "480", pts_time = "0.072", duration_time = "0.024" },
            new { stream_index = 1, size = "480", pts_time = "0.096", duration_time = "0.024" },
        },
    };
    var probeResult = probeParse.Invoke(null, new object[] {
        JsonSerializer.SerializeToUtf8Bytes(probeFixture), false, true })!;
    if ((int?)probeResult.GetType().GetProperty("Bitrate")!.GetValue(probeResult) != 2160000)
        throw new InvalidOperationException("Live TS total bitrate omitted encoded video packets");
    if (probeResult.GetType().GetProperty("DurationTicks")!.GetValue(probeResult) is not null)
        throw new InvalidOperationException("Probe sample incorrectly became live channel duration");
    Console.WriteLine("VIVOAPK_LIVE_MEASURED_VIDEO_BITRATE=PASS");
}

// Real-source regression: MKV was admitted privately, then rejected by the
// MP4-only probe gate before FFprobe ran. Keep finite formats and auxiliary
// tracks explicit; a MIME label must not admit arbitrary demuxers or data.
{
    var probeType = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.PrivateMediaProbe", true)!;
    var parse = probeType.GetMethod("Parse", BindingFlags.NonPublic | BindingFlags.Static)!;
    var fixture = JsonNode.Parse("""
        {"format":{"format_name":"matroska,webm","duration":"12.023","bit_rate":"2000000"},
         "streams":[{"index":0,"codec_type":"video","codec_name":"h264","width":640,"height":360,"avg_frame_rate":"25/1"},
                    {"index":1,"codec_type":"audio","codec_name":"aac","channels":1,"sample_rate":"48000"},
                    {"index":2,"codec_type":"subtitle","codec_name":"subrip"}]}
        """)!.AsObject();
    object Read(JsonObject value, bool finite = true) => parse.Invoke(null,
        new object[] { JsonSerializer.SerializeToUtf8Bytes(value), finite, false })!;
    foreach (var format in new[] { "mov,mp4,m4a,3gp,3g2,mj2", "matroska,webm" })
    foreach (var subtitle in new[] { "subrip", "ass", "ssa", "mov_text", "webvtt" })
    {
        var value = fixture.DeepClone().AsObject();
        value["format"]!["format_name"] = format;
        value["streams"]![2]!["codec_name"] = subtitle;
        var finiteObservation = Read(value);
        if ((string?)finiteObservation.GetType().GetProperty("Container")!.GetValue(finiteObservation)
                != (format == "matroska,webm" ? "mkv" : "mp4")
            || ((System.Collections.IEnumerable)finiteObservation.GetType().GetProperty("Streams")!
                .GetValue(finiteObservation)!).Cast<object>().Count() != 2
            || ((System.Collections.IEnumerable)finiteObservation.GetType().GetProperty("AncillaryStreams")!
                .GetValue(finiteObservation)!).Cast<object>().Count() != 1)
            throw new InvalidOperationException("Finite container/embedded text metadata rejected");
    }
    // Regression for the actual rejected MKV: H.264, six-channel AC3 and
    // twelve SubRip tracks. Metadata-only checks; no player or media fixture.
    JsonObject MultiSubtitleMetadata(int count)
    {
        var value = fixture.DeepClone().AsObject();
        value["format"]!["duration"] = "6103.389000";
        var tracks = value["streams"]!.AsArray();
        tracks[0]!["width"] = 1280;
        tracks[0]!["height"] = 536;
        tracks[0]!["avg_frame_rate"] = "24000/1001";
        tracks[1]!["codec_name"] = "ac3";
        tracks[1]!["channels"] = 6;
        while (tracks.Count < count)
            tracks.Add(new JsonObject { ["index"] = tracks.Count,
                ["codec_type"] = "subtitle", ["codec_name"] = "subrip" });
        return value;
    }
    foreach (var count in new[] { 14, 64 })
    {
        var observed = Read(MultiSubtitleMetadata(count));
        if (((System.Collections.IEnumerable)observed.GetType().GetProperty("Streams")!
                .GetValue(observed)!).Cast<object>().Count() != 2
            || ((System.Collections.IEnumerable)observed.GetType().GetProperty("AncillaryStreams")!
                .GetValue(observed)!).Cast<object>().Count() != count - 2)
            throw new InvalidOperationException("Valid multi-subtitle metadata rejected");
    }
    try { Read(MultiSubtitleMetadata(65)); throw new Exception("Unbounded finite tracks accepted"); }
    catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException) { }
    Console.WriteLine("VIVOAPK_FINITE_MULTI_SUBTITLE_METADATA=PASS");
    foreach (var mutate in new Action<JsonObject>[]
    {
        value => value["format"]!["format_name"] = "hls",
        value => value["format"]!["format_name"] = "concat",
        value => value["format"]!["format_name"] = "matroska,webm,unexpected",
        value => value["format"]!["duration"] = null,
        value => value["streams"]![2]!["codec_name"] = "unvalidated_subtitle",
        value => value["streams"]![2]!["codec_type"] = "data",
        value => value["streams"]![2]!["index"] = 1,
        value => value["streams"]![0]!["codec_name"] = "unvalidated_video",
    })
    {
        var value = fixture.DeepClone().AsObject();
        mutate(value);
        try { Read(value); throw new Exception("Uncertified finite metadata accepted"); }
        catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException) { }
    }
    try { Read(fixture, finite: false); throw new Exception("Finite format accepted as live HLS"); }
    catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException) { }
    object VideoMetadata(JsonObject value)
    {
        var finiteParsedSource = Read(value);
        return ((System.Collections.IEnumerable)finiteParsedSource.GetType().GetProperty("Streams")!
            .GetValue(finiteParsedSource)!).Cast<object>()
            .Single(track => (bool)track.GetType().GetProperty("Video")!.GetValue(track)!);
    }
    foreach (var knownAudio in new int?[] { null, 160000 })
    {
        var value = fixture.DeepClone().AsObject();
        value["streams"]![1]!["bit_rate"] = knownAudio;
        var track = VideoMetadata(value);
        if ((int?)track.GetType().GetProperty("Bitrate")!.GetValue(track) != 2000000 - (knownAudio ?? 0)
            || !(bool)track.GetType().GetProperty("BitrateIsUpperBound")!.GetValue(track)!)
            throw new InvalidOperationException("Missing finite video rate has no conservative file-rate ceiling");
    }
    foreach (var totalRate in new int?[] { null, 0, 100000 })
    {
        var value = fixture.DeepClone().AsObject();
        value["format"]!["bit_rate"] = totalRate;
        value["streams"]![1]!["bit_rate"] = 160000;
        var track = VideoMetadata(value);
        if (track.GetType().GetProperty("Bitrate")!.GetValue(track) is not null
            || (bool)track.GetType().GetProperty("BitrateIsUpperBound")!.GetValue(track)!)
            throw new InvalidOperationException("Unknown/inconsistent finite rates fabricated a video rate");
    }
    {
        var value = fixture.DeepClone().AsObject();
        value["streams"]![1]!["bit_rate"] = 160000;
        value["streams"]!.AsArray().Add(JsonNode.Parse("""
            {"index":3,"codec_type":"audio","codec_name":"aac","channels":2,"sample_rate":"48000","bit_rate":"320000"}
            """));
        var track = VideoMetadata(value);
        if ((int?)track.GetType().GetProperty("Bitrate")!.GetValue(track) != 1520000)
            throw new InvalidOperationException("Finite rate ceiling omitted a known audio track");
        value["format"]!["bit_rate"] = null;
        value["streams"]![0]!["bit_rate"] = 0;
        track = VideoMetadata(value);
        if (track.GetType().GetProperty("Bitrate")!.GetValue(track) is not null)
            throw new InvalidOperationException("Zero video rate was treated as a known track rate");
    }
    {
        var value = fixture.DeepClone().AsObject();
        value["streams"]![0]!["bit_rate"] = 1234567;
        var track = VideoMetadata(value);
        if ((int?)track.GetType().GetProperty("Bitrate")!.GetValue(track) != 1234567
            || (bool)track.GetType().GetProperty("BitrateIsUpperBound")!.GetValue(track)!)
            throw new InvalidOperationException("Observed finite video rate was overwritten");
    }
    Console.WriteLine("VIVOAPK_FINITE_MATROSKA_MP4_TEXT_AND_DENIAL=PASS");
    Console.WriteLine("VIVOAPK_FINITE_CONSERVATIVE_VIDEO_RATE=PASS");
    {
        var value = fixture.DeepClone().AsObject();
        var videoNode = value["streams"]![0]!;
        videoNode["codec_name"] = "hevc";
        videoNode["profile"] = "Main 10";
        videoNode["level"] = 150;
        videoNode["pix_fmt"] = "yuv420p10le";
        videoNode["bits_per_raw_sample"] = "0";
        videoNode["color_transfer"] = "smpte2084";
        videoNode["color_primaries"] = "bt2020";
        videoNode["color_space"] = "bt2020nc";
        videoNode["color_range"] = "tv";
        var nativeType = typeof(MegaResolverClient).Assembly.GetType(
            "Jellyfin.Plugin.VivoapkMegaAuth.PrivateNativeHls", true)!;
        var projection = nativeType.GetMethod("FromObservation", BindingFlags.NonPublic | BindingFlags.Static)!;
        var nativeSource = (MediaBrowser.Model.Dto.MediaSourceInfo)projection.Invoke(null,
            new[] { Read(value), "vod" })!;
        var nativeVideo = nativeSource.MediaStreams.Single(stream =>
            stream.Type == MediaBrowser.Model.Entities.MediaStreamType.Video);
        if (nativeSource.AnalyzeDurationMs is null or <= 0 or > 1000)
            throw new InvalidOperationException("Already-probed native source inherited excessive encoder analysis");
        if (nativeVideo.Profile != "Main 10" || nativeVideo.Level != 150
            || nativeVideo.BitDepth != 10 || nativeVideo.PixelFormat != "yuv420p10le"
            || nativeVideo.ColorPrimaries != "bt2020" || nativeVideo.ColorSpace != "bt2020nc"
            || nativeVideo.ColorTransfer != "smpte2084" || nativeVideo.ColorRange != "tv"
            || nativeVideo.VideoRangeType.ToString() != "HDR10")
            throw new InvalidOperationException("Native client lost HEVC bit-depth/HDR compatibility metadata");
        videoNode["level"] = -99;
        videoNode["bits_per_raw_sample"] = null;
        videoNode["pix_fmt"] = "yuv420p";
        videoNode["color_transfer"] = "bt709";
        var sdrSource = (MediaBrowser.Model.Dto.MediaSourceInfo)projection.Invoke(null,
            new[] { Read(value), "vod" })!;
        var sdrVideo = sdrSource.MediaStreams.Single(stream =>
            stream.Type == MediaBrowser.Model.Entities.MediaStreamType.Video);
        if (sdrVideo.BitDepth != 8 || sdrVideo.Level is not null
            || sdrVideo.VideoRangeType.ToString() != "SDR")
            throw new InvalidOperationException("Unknown level/SDR metadata became HDR");
        videoNode["pix_fmt"] = "https://untrusted.invalid/pixel";
        try { Read(value); throw new Exception("Arbitrary pixel-format reference accepted"); }
        catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException) { }
    }
    Console.WriteLine("VIVOAPK_NATIVE_HEVC_DEPTH_COLOR_METADATA=PASS");
}

// Exact dual transport used by official native players on server HLS URLs.
{
    const string own = "synthetic-native-owner-token";
    const string foreign = "synthetic-native-foreign-token";
    var type = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.NativePlaybackAuthorization", true)!;
    var parse = type.GetMethod("TryGetExplicitToken", BindingFlags.NonPublic | BindingFlags.Static)!;
    (bool Allowed, string Token) Explicit(string query, params (string Key, string Value)[] headers)
    {
        var context = new Microsoft.AspNetCore.Http.DefaultHttpContext();
        context.Request.QueryString = new Microsoft.AspNetCore.Http.QueryString(query);
        foreach (var pair in headers)
            context.Request.Headers.Append(pair.Key, pair.Value);
        object?[] arguments = { context.Request, null };
        var allowed = (bool)parse.Invoke(null, arguments)!;
        return (allowed, arguments[1] as string ?? "");
    }
    string Header(string value) => "MediaBrowser Client=\"Jellyfin for Android\", DeviceId=\"synthetic-device\", Version=\"2.7.3\", Token=\"" + value + "\"";
    foreach (var credentialCase in new[]
    {
        Explicit("?ApiKey=" + own),
        Explicit("", ("Authorization", Header(own))),
        Explicit("?ApiKey=" + own, ("Authorization", Header(own))),
        Explicit("?ApiKey=" + own, ("Authorization", Header(own)), ("X-Emby-Token", own)),
    })
        if (!credentialCase.Allowed || credentialCase.Token != own)
            throw new InvalidOperationException("Identical native credentials were rejected");
    foreach (var credentialCase in new[]
    {
        Explicit("?ApiKey=" + own, ("Authorization", Header(foreign))),
        Explicit("?ApiKey=" + foreign, ("Authorization", Header(own))),
        Explicit("?ApiKey=" + own, ("Authorization", Header(own)), ("X-Emby-Token", foreign)),
        Explicit("?ApiKey=" + own + "&ApiKey=" + own),
        Explicit("?ApiKey=" + own + "&api_key=" + own),
        Explicit("?ApiKey=" + own, ("Authorization", Header(own) + ", Token=\"" + own + "\"")),
        Explicit("?ApiKey=" + own, ("Authorization", "Bearer " + own)),
        Explicit("?ApiKey=" + own, ("Authorization", "MediaBrowser Client=\"metadata only\"")),
    })
        if (credentialCase.Allowed)
            throw new InvalidOperationException("Ambiguous native credentials were accepted");
    Console.WriteLine("VIVOAPK_NATIVE_IDENTICAL_QUERY_HEADER_TOKENS=PASS");
}

var cases = new (string Response, HttpStatusCode Status, bool Expected)[]
{
    ("{\"code\":\"SUCCESS\",\"xtream_base_url\":\"http://hidden.example\"}", HttpStatusCode.OK, true),
    ("{\"code\":\"INVALID_CREDENTIALS\"}", HttpStatusCode.OK, false),
    ("{\"code\":\"EXPIRED\"}", HttpStatusCode.OK, false),
    ("{\"code\":\"UPSTREAM_ERROR\"}", HttpStatusCode.OK, false),
    ("{\"code\":\"SUCCESS\"}", HttpStatusCode.Unauthorized, false),
    ("not-json", HttpStatusCode.OK, false),
    ("{\"wrong_field\":\"SUCCESS\"}", HttpStatusCode.OK, false),
    (new string('x', 9000), HttpStatusCode.OK, false),
};
int passed = 0;
foreach (var item in cases)
{
    using var handler = new SyntheticHandler(item.Response, item.Status);
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client);
    bool actual = await resolver.ValidateAsync("synthetic-user", "synthetic-password");
    if (actual != item.Expected || handler.Count != 1)
        throw new InvalidOperationException("Synthetic resolver regression.");
    passed++;
}
using (var handler = new SyntheticHandler("{\"code\":\"SUCCESS\"}", HttpStatusCode.OK))
{
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client);
    if (await resolver.ValidateAsync("", "irrelevant") || handler.Count != 0)
        throw new InvalidOperationException("Empty username made upstream request.");
    passed++;
}
var monitorKey = "synthetic-private-monitor-key-1234567890";
foreach (var (status, expected) in new[]
{
    ("ACTIVE", EntitlementState.Active),
    ("EXPIRED", EntitlementState.Expired),
    ("DISABLED", EntitlementState.Disabled),
    ("UPSTREAM_UNKNOWN", EntitlementState.Unavailable)
})
{
    using var handler = new SyntheticEntitlementHandler(status, monitorKey);
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client, () => monitorKey);
    if (await resolver.CheckEntitlementAsync("synthetic-user") != expected || handler.Count != 1)
        throw new InvalidOperationException("Synthetic entitlement monitor regression.");
    passed++;
}
using (var handler = new SyntheticEntitlementHandler("EXPIRED", monitorKey))
{
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client, () => null);
    if (await resolver.CheckEntitlementAsync("synthetic-user") != EntitlementState.Unavailable
        || handler.Count != 0)
        throw new InvalidOperationException("Monitor sent request without a private key.");
    passed++;
}
foreach (var (header, agent, platform) in new (string, string, string)[]
{
    ("MediaBrowser Client=\"Jellyfin for Tizen\", Device=\"Samsung TV\"", "", "tizen"),
    ("MediaBrowser Client=\"Jellyfin WebOS\", Device=\"LG TV\"", "", "webos"),
    ("MediaBrowser Client=\"Jellyfin\", Device=\"Android TV\"", "", "android_tv"),
    ("MediaBrowser Client=\"Jellyfin\", Device=\"iPhone\"", "", "ios"),
    ("MediaBrowser Client=\"Jellyfin Media Player\", Device=\"Windows\"", "", "windows"),
    ("MediaBrowser Client=\"Jellyfin\", Device=\"Android\"", "", "android"),
    ("MediaBrowser Client=\"Jellyfin Web\"", "Mozilla/5.0 (Tizen Smart TV)", "tizen"),
    ("MediaBrowser Client=\"Jellyfin Web\"", "Mozilla/5.0 (Web0S LG SmartTV)", "webos"),
    ("", "", "android")
})
{
    if (JellyfinClientPlatformDetector.FromHeaders(header, agent) != platform)
        throw new InvalidOperationException("Jellyfin client platform detection regression.");
    using var handler = new SyntheticHandler(
        "{\"code\":\"SUCCESS\",\"xtream_base_url\":\"http://hidden.example\"}", HttpStatusCode.OK, platform);
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client);
    if (!await resolver.ValidateAsync("synthetic-user", "synthetic-password", platform: platform)
        || handler.Count != 1)
        throw new InvalidOperationException("Platform-specific Mega DNS resolution failed.");
    passed++;
}
using (var handler = new SyntheticHandler("{\"code\":\"SUCCESS\"}", HttpStatusCode.OK))
{
    using var client = new HttpClient(handler) { BaseAddress = new Uri("http://localhost/") };
    var resolver = new MegaResolverClient(client);
    if (await resolver.ValidateAsync("synthetic-user", "synthetic-password", platform: "unknown")
        || handler.Count != 0)
        throw new InvalidOperationException("Unsupported client platform reached backend.");
    passed++;
}
// Verify the actual backend session-expiry contract without invoking a player.
{
    var type = typeof(MegaResolverClient).Assembly.GetType(
        "Jellyfin.Plugin.VivoapkMegaAuth.VivoapkLivePreviewChannel", true)!;
    var method = type.GetMethod("SessionRenewalDeadline", BindingFlags.NonPublic | BindingFlags.Static)!;
    var now = DateTimeOffset.UtcNow;
    var soon = now.AddSeconds(35);
    var renewalObserved = (DateTime)method.Invoke(null, new object?[] { soon })!;
    if (renewalObserved != soon.UtcDateTime.AddSeconds(-10))
        throw new InvalidOperationException("Private token renewal exceeded authoritative expiry.");
    var far = now.AddMinutes(10);
    var bound = (DateTime)method.Invoke(null, new object?[] { far })!;
    if (bound < now.UtcDateTime.AddMinutes(3.9) || bound > DateTime.UtcNow.AddMinutes(4))
        throw new InvalidOperationException("Private token renewal lost its bounded lifetime.");
    passed++;
}
Console.WriteLine($"VivoAPK Jellyfin auth and monitor synthetic checks: {passed}/{passed} PASS");

// Read the actual ordinary plugin DLL, not a source-linked harness or a
// reflection load of all Jellyfin-dependent types. The shared guard and
// regular opt-in must exist; the fixture-only transport must not.
var assembly = typeof(MegaResolverClient).Assembly;
using (var dll = File.OpenRead(assembly.Location))
using (var pe = new PEReader(dll))
{
    var reader = pe.GetMetadataReader();
    var names = reader.TypeDefinitions.Select(h =>
        reader.GetString(reader.GetTypeDefinition(h).Name)).ToHashSet(StringComparer.Ordinal);
    if (!names.Contains("PrivateNativeHls") || !names.Contains("PrivateLiveRecovery")
        || !names.Contains("PrivatePlaybackResponse") || names.Contains("PrivateHlsNativeLab")
        || !names.Contains("NativePlaybackFilter") || !names.Contains("NativePrivatePlaybackMode"))
        throw new InvalidOperationException("Ordinary plugin shared/fixture type boundary failed.");
}
Console.WriteLine("VIVOAPK_REGULAR_DLL_SHARED_NATIVE_CORE=PASS");

// Exercise the actual common response sanitizer in the normal assembly.
var sanitizer = assembly.GetType("Jellyfin.Plugin.VivoapkMegaAuth.PrivatePlaybackResponse", true)!
    .GetMethod("SanitizePlaybackInfo", BindingFlags.Static | BindingFlags.NonPublic)
    ?? throw new InvalidOperationException("Shared sanitizer not found.");
var response = JsonNode.Parse("""
    {"PlaySessionId":"safe","MediaSources":[{"Id":"safe-id","Path":"http://127.0.0.1:12345/vivoapk/opaque/index.m3u8",
    "EncoderPath":"http://127.0.0.1:12345/vivoapk/opaque/index.m3u8","TranscodingUrl":"/Videos/item/master.m3u8"}]}
    """)!;
sanitizer.Invoke(null, [response]);
var result = response.ToJsonString();
if (result.Contains("/vivoapk/", StringComparison.OrdinalIgnoreCase)
    || !result.Contains("/Videos/item/master.m3u8", StringComparison.Ordinal)
    || response["MediaSources"]![0]!["Id"]!.GetValue<string>() != "safe-id")
    throw new InvalidOperationException("Normal DLL leaked private source or removed native playback route.");
foreach (var path in new[] {
    "http://127.0.0.1:12345/vivoapk/opaque/index.m3u8",
    "http://127.0.0.1:12345/%2fvivoapk%2fopaque",
    "/srv/projects/Vivoapk/run/backend.sock",
    "private-hls-fixture.key"})
{
    var unsafeResponse = new JsonObject { ["TranscodingUrl"] = path };
    bool refused = false;
    try { sanitizer.Invoke(null, [unsafeResponse]); }
    catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException)
    { refused = true; }
    if (!refused)
        throw new InvalidOperationException("Normal DLL accepted unexpected private source reference.");
}
Console.WriteLine("VIVOAPK_REGULAR_DLL_PRIVATE_RESPONSE_SANITATION=PASS");

// The optional rolling policy is a pure, exact output-suffix transform.
// Do not use any provider path or alter codec/input parameters.
var windowRewrite = assembly.GetType("Jellyfin.Plugin.VivoapkMegaAuth.StockLiveWindowArguments", true)!
    .GetMethod("Rewrite", BindingFlags.Static | BindingFlags.NonPublic)!;
const string stockLiveArgs = "-i fixture -codec:v:0 copy -codec:a:0 copy -f hls -hls_segment_type mpegts -hls_playlist_type event -hls_list_size 0 -y output.m3u8";
const string expectedWindowArgs = "-i fixture -codec:v:0 copy -codec:a:0 copy -f hls -hls_segment_type mpegts -hls_list_size 12 -hls_delete_threshold 12 -hls_flags delete_segments+temp_file -y output.m3u8";
if ((string?)windowRewrite.Invoke(null, [stockLiveArgs]) != expectedWindowArgs)
    throw new InvalidOperationException("Native live output policy changed unexpected arguments.");
foreach (var incompatible in new[] {
    stockLiveArgs.Replace("event", "vod", StringComparison.Ordinal),
    stockLiveArgs.Replace("mpegts", "fmp4", StringComparison.Ordinal),
    stockLiveArgs + " -hls_list_size 99",
    stockLiveArgs.Replace(" -y ", " -hls_flags append_list -y ", StringComparison.Ordinal),
    stockLiveArgs + " " + stockLiveArgs,
})
{
    bool refused = false;
    try { windowRewrite.Invoke(null, [incompatible]); }
    catch (TargetInvocationException ex) when (ex.InnerException is InvalidOperationException) { refused = true; }
    if (!refused) throw new InvalidOperationException("Unexpected stock output arguments accepted.");
}
Console.WriteLine("VIVOAPK_STOCK_LIVE_WINDOW_EXACT_SUFFIX_AND_DENIAL=PASS");


internal sealed class SyntheticHandler(string body, HttpStatusCode status, string expectedPlatform = "android") : HttpMessageHandler
{
    public int Count { get; private set; }

    protected override async Task<HttpResponseMessage> SendAsync(
        HttpRequestMessage request, CancellationToken cancellationToken)
    {
        Count++;
        if (request.Method != HttpMethod.Post ||
            request.RequestUri?.AbsolutePath != "/v1/session/resolve")
            throw new InvalidOperationException("Wrong endpoint.");

        string requestBody = await request.Content!.ReadAsStringAsync(cancellationToken);
        using var json = JsonDocument.Parse(requestBody);
        if (json.RootElement.GetProperty("platform").GetString() != expectedPlatform ||
            json.RootElement.GetProperty("username").GetString() != "synthetic-user" ||
            json.RootElement.GetProperty("password").GetString() != "synthetic-password")
            throw new InvalidOperationException("Incorrect automatic DNS/username/password request.");

        return new HttpResponseMessage(status) { Content = new StringContent(body) };
    }
}

internal sealed class SyntheticEntitlementHandler(string state, string secret) : HttpMessageHandler
{
    public int Count { get; private set; }

    protected override async Task<HttpResponseMessage> SendAsync(
        HttpRequestMessage request, CancellationToken cancellationToken)
    {
        Count++;
        if (request.Method != HttpMethod.Post ||
            request.RequestUri?.AbsolutePath != "/_internal/entitlement/status" ||
            !request.Headers.TryGetValues("X-Vivoapk-Monitor-Key", out var keys) ||
            keys.Single() != secret)
            throw new InvalidOperationException("Private monitor protocol mismatch.");
        using var body = JsonDocument.Parse(
            await request.Content!.ReadAsStringAsync(cancellationToken));
        if (body.RootElement.GetProperty("username").GetString() != "synthetic-user")
            throw new InvalidOperationException("Monitor identity mismatch.");
        return new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = new StringContent(JsonSerializer.Serialize(new { state }))
        };
    }
}
