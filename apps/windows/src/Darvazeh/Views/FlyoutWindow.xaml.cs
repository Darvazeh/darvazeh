using System;
using System.Linq;
using System.Runtime.InteropServices;
using Darvazeh.Logic;
using Darvazeh.Services;
using Microsoft.UI;
using Microsoft.UI.Windowing;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Input;
using Microsoft.UI.Xaml.Media;
using Windows.ApplicationModel.DataTransfer;
using Windows.Foundation;
using Windows.Graphics;
using Windows.System;

namespace Darvazeh.Views;

public sealed partial class FlyoutWindow : Window
{
    private const double WidthDip = 360;
    private const double MarginDip = 12;

    private readonly App _app;
    private readonly IntPtr _hwnd;
    private bool _syncing, _closing;
    private string _serversSig = "";
    private string[] _serverUrls = [];
    private DateTime _hiddenAt;

    public FlyoutWindow(App app)
    {
        _app = app;
        InitializeComponent();
        _hwnd = WinRT.Interop.WindowNative.GetWindowHandle(this);

        // A borderless, non-resizable surface that is not in Alt+Tab or the taskbar.
        AppWindow.SetPresenter(OverlappedPresenter.CreateForContextMenu());
        AppWindow.IsShownInSwitchers = false;
        AppWindow.SetIcon(System.IO.Path.Combine(AppContext.BaseDirectory, "Assets", "app.ico"));

        Activated += (_, e) =>
        {
            if (e.WindowActivationState == WindowActivationState.Deactivated) HideFlyout();
        };
        AppWindow.Closing += (_, e) =>
        {
            if (_closing) return;
            e.Cancel = true;
            HideFlyout();
        };

        AddKey(VirtualKey.Escape, VirtualKeyModifiers.None, HideFlyout);
        AddKey(VirtualKey.Enter, VirtualKeyModifiers.Control, () => _ = _app.ToggleConnectionAsync());
        AddKey(VirtualKey.F5, VirtualKeyModifiers.None, () => _ = _app.UpdateListAsync());
        AddKey(VirtualKey.S, VirtualKeyModifiers.Control, () => _app.ShowSettings());

        Update(app.View);
        app.ViewChanged += Update;
    }

    public bool IsShown => AppWindow.IsVisible;

    /// <summary>True right after the flyout hid because the tray icon was clicked.</summary>
    public bool JustHidden => DateTime.UtcNow - _hiddenAt < TimeSpan.FromMilliseconds(300);

    private void AddKey(VirtualKey key, VirtualKeyModifiers mods, Action run)
    {
        var a = new KeyboardAccelerator { Key = key, Modifiers = mods };
        a.Invoked += (_, e) => { e.Handled = true; run(); };
        Root.KeyboardAccelerators.Add(a);
    }

    // ------------------------------------------------------------ placement

    /// <summary>Opens the flyout next to the tray: the corner of the work area nearest the cursor.</summary>
    public void ShowNearTray()
    {
        TrayTip.IsOpen = !_app.Settings.TrayTipDone;
        GetCursorPos(out var cursor);
        var area = DisplayArea.GetFromPoint(new PointInt32(cursor.X, cursor.Y), DisplayAreaFallback.Primary);
        var work = area.WorkArea;
        var outer = area.OuterBounds;

        var scale = Native.Scale(_hwnd);
        Root.Measure(new Size(WidthDip, double.PositiveInfinity));
        var w = (int)Math.Ceiling(WidthDip * scale);
        var h = (int)Math.Ceiling(Math.Min(Root.DesiredSize.Height, work.Height / scale - 2 * MarginDip) * scale);
        var m = (int)(MarginDip * scale);

        // The tray is where the taskbar is: bottom by default, but it can be on any edge,
        // and on a right-to-left Windows the clock is on the left.
        var left = cursor.X < work.X + work.Width / 2;
        var top = work.Y > outer.Y;
        var x = left ? work.X + m : work.X + work.Width - w - m;
        var y = top ? work.Y + m : work.Y + work.Height - h - m;
        AppWindow.MoveAndResize(new RectInt32(x, y, w, h));

        AppWindow.Show(true);
        Activate();
        Native.SetForegroundWindow(_hwnd);
        PowerButton.Focus(FocusState.Programmatic);
    }

    public void HideFlyout()
    {
        if (!AppWindow.IsVisible) return;
        _hiddenAt = DateTime.UtcNow;
        AppWindow.Hide();
    }

    public void CloseForGood()
    {
        _closing = true;
        _app.ViewChanged -= Update;
        Close();
    }

    [StructLayout(LayoutKind.Sequential)]
    private struct POINT { public int X, Y; }

    [DllImport("user32.dll")]
    private static extern bool GetCursorPos(out POINT p);

    // --------------------------------------------------------------- render

    private void Update(View v)
    {
        _syncing = true;
        StateTitle.Text = v.Title;
        StateLine.Text = v.Line;
        StateTitle.Foreground = v.State switch
        {
            UiState.Connected => Brush("ConnectedTextBrush"),
            UiState.Connecting => Brush("BusyTextBrush"),
            _ => null,
        };
        if (StateTitle.Foreground is null) StateTitle.ClearValue(TextBlock.ForegroundProperty);

        PowerButton.IsEnabled = v.CanControl;
        AutomationProperties.SetName(PowerButton, v.PowerLabel);
        ToolTipService.SetToolTip(PowerButton, v.PowerLabel);
        switch (v.State)
        {
            case UiState.Connected:
                PowerButton.Background = Brush("ConnectedFillBrush");
                PowerButton.Foreground = Brush("ConnectedInkBrush");
                PowerButton.BorderBrush = Brush("ConnectedFillBrush");
                break;
            case UiState.Connecting:
                PowerButton.ClearValue(Control.BackgroundProperty);
                PowerButton.Foreground = Brush("BusyTextBrush");
                PowerButton.BorderBrush = Brush("BusyFillBrush");
                break;
            default:
                PowerButton.ClearValue(Control.BackgroundProperty);
                PowerButton.ClearValue(Control.ForegroundProperty);
                PowerButton.ClearValue(Control.BorderBrushProperty);
                break;
        }

        Progress.Visibility = v.ShowProgress ? Visibility.Visible : Visibility.Collapsed;
        Progress.IsIndeterminate = v.ProgressPercent is null;
        if (v.ProgressPercent is { } pct) Progress.Value = pct;
        RetryButton.Visibility = v.State == UiState.Offline ? Visibility.Visible : Visibility.Collapsed;

        if (v.StaleBrowser is { } browser)
        {
            StaleBar.Title = $"مرورگر {Text.Ltr(browser)} یک‌بار باید ری‌استارت شود";
            StaleBar.Message = "از قبل باز بوده و هنوز از دروازه استفاده نمی‌کند. تب‌ها دوباره باز می‌شوند.";
            StaleButton.Content = "ری‌استارت";
            StaleButton.Tag = browser;
            StaleBar.IsOpen = true;
        }
        else
        {
            StaleBar.IsOpen = false;
        }

        ModeButtons.SelectedIndex = v.ModeAll ? 1 : 0;
        ModeButtons.IsEnabled = v.CanControl;

        ConnectionCard.Visibility = v.State == UiState.Connected ? Visibility.Visible : Visibility.Collapsed;
        if (v.State == UiState.Connected)
        {
            LocationText.Text = v.Location;
            PingText.Text = v.Ping;
            IpText.Text = v.ExitIp;
            IspText.Text = v.Isp;
            TrafficText.Text = $"↓ {Text.Ltr(v.Down)}   ↑ {Text.Ltr(v.Up)}   مدت اتصال {Text.Ltr(v.Uptime)}";
        }

        var sig = string.Join("|", v.Servers.Select(s => s.Url + s.Current)) + v.State;
        if (sig != _serversSig)
        {
            _serversSig = sig;
            _serverUrls = v.Servers.Select(s => s.Url).ToArray();
            ServerBox.Items.Clear();
            foreach (var s in v.Servers) ServerBox.Items.Add($"{s.Title.Replace(" · در حال استفاده", "")} · {s.Latency}");
            ServerBox.SelectedIndex = Array.FindIndex(v.Servers.ToArray(), s => s.Current);
        }
        ServerBox.IsEnabled = v.State == UiState.Connected && _serverUrls.Length > 0;
        ServerBox.PlaceholderText = v.State == UiState.Connected ? "یک سرور انتخاب کن" : "اول وصل شو، بعد سرور را انتخاب کن";
        _syncing = false;

        if (AppWindow.IsVisible) Resize();
    }

    private void Resize()
    {
        var scale = Native.Scale(_hwnd);
        Root.Measure(new Size(WidthDip, double.PositiveInfinity));
        var h = (int)Math.Ceiling(Root.DesiredSize.Height * scale);
        var pos = AppWindow.Position;
        var size = AppWindow.Size;
        if (Math.Abs(size.Height - h) < 2) return;
        // Grow upwards when the flyout sits at the bottom of the screen.
        var area = DisplayArea.GetFromWindowId(AppWindow.Id, DisplayAreaFallback.Primary).WorkArea;
        var bottomAligned = pos.Y + size.Height >= area.Y + area.Height - (int)(MarginDip * scale) - 2;
        var y = bottomAligned ? pos.Y + size.Height - h : pos.Y;
        AppWindow.MoveAndResize(new RectInt32(pos.X, Math.Max(area.Y, y), size.Width, h));
    }

    private static Brush Brush(string key) => (Brush)Application.Current.Resources[key];

    // -------------------------------------------------------------- actions

    private void OnPower(object sender, RoutedEventArgs e) => _ = _app.ToggleConnectionAsync();
    private void OnSettings(object sender, RoutedEventArgs e) => _app.ShowSettings();
    private void OnRetry(object sender, RoutedEventArgs e) => _app.ServiceRetry();
    private void OnTipClosed(InfoBar sender, InfoBarClosedEventArgs args) => _app.DismissTrayTip();

    private void OnMode(object sender, SelectionChangedEventArgs e)
    {
        if (_syncing || ModeButtons.SelectedIndex < 0) return;
        var all = ModeButtons.SelectedIndex == 1;
        if (all != _app.View.ModeAll) _ = _app.SetModeAsync(all);
    }

    private void OnServer(object sender, SelectionChangedEventArgs e)
    {
        if (_syncing || ServerBox.SelectedIndex < 0 || ServerBox.SelectedIndex >= _serverUrls.Length) return;
        _ = _app.UseAsync(_serverUrls[ServerBox.SelectedIndex]);
    }

    private void OnRestartBrowser(object sender, RoutedEventArgs e)
    {
        if (StaleButton.Tag is string name) _ = _app.RestartBrowserAsync(name);
        StaleBar.IsOpen = false;
    }

    private void OnCopyIp(object sender, RoutedEventArgs e)
    {
        var p = new DataPackage();
        p.SetText(IpText.Text);
        Clipboard.SetContent(p);
    }
}
