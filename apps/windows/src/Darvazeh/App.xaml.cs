using System;
using System.Diagnostics;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using Darvazeh.Logic;
using Darvazeh.Services;
using Darvazeh.Views;
using Microsoft.UI.Dispatching;
using Microsoft.UI.Xaml;

namespace Darvazeh;

/// <summary>
/// Owns the tray icon, the flyout and the settings window, and keeps one
/// <see cref="View"/> of the service that all three show. Every action goes
/// through the local API (docs/api.md).
/// </summary>
public partial class App : Application
{
    public static new App Current { get; private set; } = null!;

    private readonly bool _background, _openSettings;
    private DispatcherQueue _ui = null!;
    private DispatcherQueueTimer? _timer;
    private TrayController? _tray;
    private FlyoutWindow? _flyout;
    private SettingsWindow? _settings;
    private DateTime _pendingConnectUntil;
    private bool _userDisconnect;
    private int _tick;
    private readonly object _logLock = new();

    public ApiClient Api { get; } = new(Program.Port);
    public ServiceHost Service { get; private set; } = null!;
    public AppSettings Settings { get; private set; } = null!;
    public View View { get; private set; } = Presenter.Make(null, DateTimeOffset.Now);
    public Status? LastStatus { get; private set; }
    public string Version { get; } = typeof(App).Assembly.GetName().Version?.ToString(3) ?? "0.0.0";
    public static string Exe => Environment.ProcessPath ?? Path.Combine(AppContext.BaseDirectory, "Darvazeh.exe");

    /// <summary>Raised on the UI thread whenever <see cref="View"/> changes.</summary>
    public event Action<View>? ViewChanged;

    public App(bool background, bool settings)
    {
        _background = background;
        _openSettings = settings;
        Current = this;
        InitializeComponent();
        // A tray app keeps running when its windows close.
        DispatcherShutdownMode = DispatcherShutdownMode.OnExplicitShutdown;
        UnhandledException += (_, e) => Log("unhandled: " + e.Exception);
    }

    protected override void OnLaunched(LaunchActivatedEventArgs args)
    {
        _ui = DispatcherQueue.GetForCurrentThread();
        Directory.CreateDirectory(Program.DataDir);
        Settings = AppSettings.Load(Path.Combine(Program.DataDir, "app.json"));
        Service = ServiceHost.NextToApp(Program.Port, Api, Log);

        // Point Windows and Firefox at the PAC once; safe on every start.
        _ = Task.Run(() => Service.Run("pac install"));

        var firstRun = !Settings.FirstRunDone;
        if (firstRun)
        {
            try { Startup.Set(true, Exe); } catch (Exception e) { Log("startup: " + e.Message); }
            Settings.FirstRunDone = true;
            Settings.Save();
        }

        _tray = new TrayController(this);
        _flyout = new FlyoutWindow(this);

        _timer = _ui.CreateTimer();
        _timer.Interval = TimeSpan.FromSeconds(1);
        _timer.Tick += async (_, _) => await RefreshAsync();
        _timer.Start();
        _ = Task.Run(Service.EnsureAsync);
        _ = RefreshAsync();

        // A second start (Start menu, desktop shortcut) asks us to show the flyout.
        new Thread(() =>
        {
            using var ev = new EventWaitHandle(false, EventResetMode.AutoReset, Program.ShowEventName);
            while (ev.WaitOne()) _ui.TryEnqueue(ShowFlyout);
        }) { IsBackground = true, Name = "show-requests" }.Start();

        if (_openSettings) ShowSettings();
        else if (!_background || firstRun) ShowFlyout();
    }

    // ------------------------------------------------------------------ state

    public async Task RefreshAsync()
    {
        var st = await Api.StatusAsync();
        if (++_tick % 5 == 0) _ = Task.Run(Service.EnsureAsync);
        LastStatus = st;
        var pending = DateTime.UtcNow < _pendingConnectUntil && st is { State: "disconnected" };
        var next = Presenter.Make(st, DateTimeOffset.Now, pending);
        var windowVisible = (_flyout?.IsShown ?? false) || (_settings?.IsShown ?? false);
        if (Presenter.Notification(View, next, _userDisconnect, windowVisible) is { } note && Settings.Notifications)
            _tray?.Notify(note);
        if (next.State == UiState.Connected) _userDisconnect = false;
        View = next;
        ViewChanged?.Invoke(next);
    }

    private async Task PostAsync(string name, params (string, string)[] args)
    {
        await Api.PostAsync(name, args);
        await RefreshAsync();
    }

    // ---------------------------------------------------------------- actions

    public Task ToggleConnectionAsync()
    {
        if (View.State == UiState.Offline) return Task.CompletedTask;
        if (View.State == UiState.Disconnected)
        {
            _pendingConnectUntil = DateTime.UtcNow.AddSeconds(3); // show "connecting" at once
            _userDisconnect = false;
            return PostAsync("connect");
        }
        _pendingConnectUntil = default;
        _userDisconnect = true;
        return PostAsync("disconnect");
    }

    public Task SetModeAsync(bool all) => PostAsync("mode", ("v", all ? "all" : "iran"));
    public Task SetAutoConnectAsync(bool on) => PostAsync("auto_connect", ("v", on ? "1" : "0"));
    public Task UseAsync(string url) => PostAsync("use", ("url", url));
    public Task UpdateListAsync() => PostAsync("update");
    public Task RestartBrowserAsync(string name) => PostAsync("restart_browser", ("name", name));

    public async Task<bool> AddServerAsync(string url)
    {
        var ok = await Api.PostAsync("add", ("url", url));
        await RefreshAsync();
        return ok;
    }

    public bool SetStartup(bool on)
    {
        try { Startup.Set(on, Exe); } catch (Exception e) { Log("startup: " + e.Message); }
        return Startup.IsEnabled;
    }

    public void SetNotifications(bool on)
    {
        Settings.Notifications = on;
        Settings.Save();
    }

    public void DismissTrayTip()
    {
        Settings.TrayTipDone = true;
        Settings.Save();
    }

    public void ServiceRetry() => _ = Task.Run(Service.EnsureAsync);

    public void OpenUrl(string url) =>
        Process.Start(new ProcessStartInfo(url) { UseShellExecute = true });

    public void OpenLogFolder() => OpenUrl(Program.DataDir);

    // ---------------------------------------------------------------- windows

    public void ShowFlyout() => _flyout?.ShowNearTray();

    public void ToggleFlyout()
    {
        if (_flyout is null) return;
        if (_flyout.IsShown || _flyout.JustHidden) _flyout.HideFlyout();
        else _flyout.ShowNearTray();
    }

    public void ShowSettings(string page = "general")
    {
        _flyout?.HideFlyout();
        if (_settings is null)
        {
            _settings = new SettingsWindow(this);
            _settings.Closed += (_, _) => _settings = null;
        }
        _settings.Open(page);
    }

    public void Quit()
    {
        _timer?.Stop();
        Service.Stop();
        _tray?.Dispose();
        _settings?.Close();
        _flyout?.CloseForGood();
        Api.Dispose();
        Exit();
    }

    public void Log(string line)
    {
        try
        {
            lock (_logLock)
                File.AppendAllText(Path.Combine(Program.DataDir, "app.log"), $"{DateTime.Now:yyyy-MM-dd HH:mm:ss} {line}{Environment.NewLine}");
        }
        catch (IOException) { }
    }
}
