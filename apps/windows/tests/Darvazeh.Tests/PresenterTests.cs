using System.Net;
using System.Text;
using System.Text.Json;
using Darvazeh.Logic;
using Xunit;

namespace Darvazeh.Tests;

public class PresenterTests
{
    private static Status Parse(string json) => JsonSerializer.Deserialize(json, Json.Default.Status)!;

    private const string Connected = """
        {"state":"connected","mode":"all","auto_connect":true,"since":1765878000.0,
         "current":"socks5://1.2.3.4:1080",
         "exit":{"exit_ip":"1.2.3.4","city":"Tehran","isp":"Pars Online","latency":0.41},
         "bytes_up":10,"bytes_down":2048,"connections":3,"progress":null,"updating":false,
         "pool_age_hours":0.5,
         "servers":[{"url":"socks5://1.2.3.4:1080","city":"Tehran","isp":"Pars Online","latency":0.41},
                    {"url":"http://5.6.7.8:80","city":"","isp":"","latency":1.0}],
         "stale_browsers":["firefox"],"log_seq":57}
        """;

    [Fact]
    public void Offline()
    {
        var v = Presenter.Make(null, DateTimeOffset.UnixEpoch);
        Assert.Equal(UiState.Offline, v.State);
        Assert.Equal("سرویس در دسترس نیست", v.Title);
        Assert.False(v.CanControl);
        Assert.Equal(TrayGlyph.Off, v.Glyph);
    }

    [Fact]
    public void ConnectedMatchesDesignCopy()
    {
        var now = DateTimeOffset.FromUnixTimeSeconds(1765878000 + 754);
        var v = Presenter.Make(Parse(Connected), now);
        Assert.Equal(UiState.Connected, v.State);
        Assert.Equal(TrayGlyph.On, v.Glyph);
        Assert.Equal("وصل", v.Title);
        Assert.Equal("با IP ایران، از تهران", v.Line);
        Assert.Equal("دروازه: متصل · تهران", v.Tooltip);
        Assert.Equal("ایران · تهران", v.Location);
        Assert.Equal("410 ms", v.Ping);
        Assert.Equal("2.0 KB", v.Down);
        Assert.Equal("10 B", v.Up);
        Assert.Equal("12:34", v.Uptime);
        Assert.Equal("firefox", v.StaleBrowser);
        Assert.True(v.ModeAll && v.AutoConnect);
        Assert.Equal(2, v.Servers.Count);
        Assert.True(v.Servers[0].Current);
        Assert.Equal("تهران · در حال استفاده", v.Servers[0].Title);
        Assert.Equal("ایران", v.Servers[1].Title);
        Assert.Equal("⁦1000 ms⁩", v.Servers[1].Latency);
        Assert.Equal("۲ سرور ایرانیِ سالم", v.ServersTitle);
        Assert.Equal("به‌روز شده: ۳۰ دقیقه پیش", v.PoolAge);
    }

    [Fact]
    public void ConnectingShowsProgress()
    {
        var v = Presenter.Make(Parse("""{"state":"connecting","mode":"iran","progress":[12,40,"Testing servers"]}"""), DateTimeOffset.UnixEpoch);
        Assert.Equal(UiState.Connecting, v.State);
        Assert.Equal(TrayGlyph.Busy, v.Glyph);
        Assert.Equal("Testing servers (۱۲ از ۴۰)", v.Line);
        Assert.Equal(30, v.ProgressPercent);
        Assert.True(v.ShowProgress);
    }

    [Fact]
    public void PendingConnectLooksLikeConnecting()
    {
        var st = Parse("""{"state":"disconnected","mode":"iran"}""");
        var off = Presenter.Make(st, DateTimeOffset.UnixEpoch);
        Assert.Equal(UiState.Disconnected, off.State);
        Assert.Equal("خاموش", off.Title);
        Assert.Equal("یک لمس تا ایران", off.Line);
        Assert.Equal("روشن کردن دروازه", off.PowerLabel);
        var v = Presenter.Make(st, DateTimeOffset.UnixEpoch, pendingConnect: true);
        Assert.Equal(UiState.Connecting, v.State);
        Assert.Null(v.ProgressPercent);
    }

    [Fact]
    public void Notifications()
    {
        var off = Presenter.Make(Parse("""{"state":"disconnected"}"""), DateTimeOffset.UnixEpoch);
        var on = Presenter.Make(Parse(Connected), DateTimeOffset.UnixEpoch);
        Assert.Equal("متصل شدید · ایران · تهران", Presenter.Notification(off, on, false, false));
        Assert.Null(Presenter.Notification(off, on, false, windowVisible: true));
        Assert.NotNull(Presenter.Notification(on, off, userAskedDisconnect: false, false));
        Assert.Null(Presenter.Notification(on, off, userAskedDisconnect: true, false));
        Assert.Null(Presenter.Notification(on, on, false, false));
    }
}

public class TextTests
{
    [Theory]
    [InlineData(0, "0 B")]
    [InlineData(1023, "1023 B")]
    [InlineData(1536, "1.5 KB")]
    [InlineData(5L << 20, "5.0 MB")]
    public void Bytes(long n, string want) => Assert.Equal(want, Text.Bytes(n));

    [Fact]
    public void Cities()
    {
        Assert.Equal("تهران", Text.City("Tehran"));
        Assert.Equal("مشهد", Text.City(" mashhad "));
        Assert.Equal("", Text.City(null));
        Assert.Equal("⁦Neyshabur⁩", Text.City("Neyshabur"));
    }

    [Theory]
    [InlineData("socks5://1.2.3.4:1080", true)]
    [InlineData("socks4://h:1", true)]
    [InlineData("http://h:8080", true)]
    [InlineData("https://h", false)]
    [InlineData("socks5://", false)]
    [InlineData("socks5://a b", false)]
    [InlineData("", false)]
    public void ServerUrls(string s, bool ok) => Assert.Equal(ok, Text.IsServerUrl(s));

    [Fact]
    public void Misc()
    {
        Assert.Equal("410 ms", Text.Millis(0.4096));
        Assert.Equal("1:02:03", Text.Duration(new TimeSpan(1, 2, 3)));
        Assert.Equal("۱۲۳", Text.Fa(123));
        Assert.Equal("1.2.3.4:1080", Text.Host("socks5://1.2.3.4:1080"));
    }
}

public class ApiClientTests
{
    private sealed class Fake(Func<HttpRequestMessage, HttpResponseMessage> answer) : HttpMessageHandler
    {
        public List<HttpRequestMessage> Requests { get; } = [];
        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage r, CancellationToken ct)
        {
            Requests.Add(r);
            return Task.FromResult(answer(r));
        }
    }

    private static HttpResponseMessage JsonAnswer(string body) =>
        new(HttpStatusCode.OK) { Content = new StringContent(body, Encoding.UTF8, "application/json") };

    [Fact]
    public async Task SendsHeaderAndParses()
    {
        var fake = new Fake(r => r.RequestUri!.AbsolutePath == "/api/status"
            ? JsonAnswer("""{"state":"connected","servers":[]}""")
            : JsonAnswer("""{"ok":true}"""));
        using var c = new ApiClient(new Uri("http://127.0.0.1:8899"), fake);
        var st = await c.StatusAsync();
        Assert.Equal("connected", st!.State);
        Assert.True(await c.PostAsync("mode", ("v", "all")));
        Assert.All(fake.Requests, r => Assert.Equal("1", r.Headers.GetValues("X-Darvazeh").Single()));
        Assert.Equal(HttpMethod.Post, fake.Requests[1].Method);
        Assert.Equal("/api/mode?v=all", fake.Requests[1].RequestUri!.PathAndQuery);
    }

    [Fact]
    public async Task FailuresAreNullOrFalse()
    {
        using var c = new ApiClient(new Uri("http://127.0.0.1:8899"), new Fake(_ => new HttpResponseMessage(HttpStatusCode.Forbidden)));
        Assert.Null(await c.StatusAsync());
        Assert.False(await c.PostAsync("connect"));
        using var down = new ApiClient(new Uri("http://127.0.0.1:1"), new HttpClientHandler { UseProxy = false });
        Assert.Null(await down.StatusAsync());
    }

    [Fact]
    public void SettingsRoundTrip()
    {
        var path = Path.Combine(Path.GetTempPath(), Guid.NewGuid() + ".json");
        var s = AppSettings.Load(path);
        Assert.True(s.Notifications);
        s.Notifications = false;
        s.TrayTipDone = true;
        s.Save();
        var t = AppSettings.Load(path);
        Assert.False(t.Notifications);
        Assert.True(t.TrayTipDone);
        File.Delete(path);
    }
}
