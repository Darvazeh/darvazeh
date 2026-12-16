using System;
using System.Linq;
using System.Numerics;
using System.Runtime.InteropServices;
using Darvazeh.Logic;
using Darvazeh.Services;
using Microsoft.UI;
using Microsoft.UI.Composition;
using Microsoft.UI.Windowing;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;
using Microsoft.UI.Xaml.Hosting;
using Microsoft.UI.Xaml.Input;
using Microsoft.UI.Xaml.Media;
using Microsoft.UI.Xaml.Media.Animation;
using Microsoft.UI.Xaml.Shapes;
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

    // The gate switch: knob travel and the glow behind the track.
    private const double KnobTravel = 184 - 64 - 12;
    private readonly Windows.UI.ViewManagement.UISettings _ui = new();
    private DropShadow? _glow;
    private Compositor? _compositor;
    private UiState? _switchState;
    private bool _hover;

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

        SetUpGlow();
        Update(app.View);
        app.ViewChanged += Update;
        Root.ActualThemeChanged += (_, _) => { _switchState = null; Update(_app.View); };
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
        GateSwitch.Focus(FocusState.Programmatic);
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

        RenderSwitch(v);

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

        ModeIranButton.IsChecked = !v.ModeAll;
        ModeAllButton.IsChecked = v.ModeAll;
        ModeIranButton.IsEnabled = ModeAllButton.IsEnabled = v.CanControl;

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

    // ---------------------------------------------------------- gate switch

    private void SetUpGlow()
    {
        // A soft glow in the shape of the track, drawn by the compositor behind it.
        var visual = ElementCompositionPreview.GetElementVisual(GlowHost);
        _compositor = visual.Compositor;
        _glow = _compositor.CreateDropShadow();
        _glow.BlurRadius = 36;
        _glow.Offset = Vector3.Zero;
        _glow.Opacity = 0;
        _glow.Mask = Track.GetAlphaMask();
        var sprite = _compositor.CreateSpriteVisual();
        sprite.Size = new Vector2(184, 76);
        sprite.Shadow = _glow;
        ElementCompositionPreview.SetElementChildVisual(GlowHost, sprite);
    }

    private void RenderSwitch(View v)
    {
        GateSwitch.IsEnabled = v.CanControl;
        GateSwitch.Opacity = v.State == UiState.Offline ? 0.45 : 1;
        AutomationProperties.SetName(GateSwitch, v.PowerLabel);
        ToolTipService.SetToolTip(GateSwitch, v.PowerLabel + " (Ctrl+Enter)");
        GateSwitch.IsChecked = v.State is UiState.Connected or UiState.Connecting;

        StateTitle.Foreground = v.State switch
        {
            UiState.Connected => Brush("ConnectedTextBrush"),
            UiState.Connecting => Brush("BusyTextBrush"),
            _ => null,
        };
        if (StateTitle.Foreground is null) StateTitle.ClearValue(TextBlock.ForegroundProperty);

        if (_switchState == v.State) return;
        var animate = _switchState is not null && _ui.AnimationsEnabled;
        _switchState = v.State;

        var on = v.State == UiState.Connected;
        var busy = v.State == UiState.Connecting;
        Track.Fill = on ? Brush("TrackOnBrush") : Brush(_hover ? "TrackOffHoverBrush" : "TrackOffBrush");
        KnobFill.Fill = Brush(on ? "KnobOnBrush" : "KnobOffBrush");
        GateArch.Fill = Brush(on ? "GateOnArchBrush" : busy ? "BusyTextBrush" : "GateOffArchBrush");
        GateDoor.Fill = Brush(on || busy ? "GateOnDoorBrush" : "GateOffDoorBrush");

        // The knob slides to the end when on or connecting.
        var to = on || busy ? KnobTravel : 0;
        if (animate)
        {
            var anim = new DoubleAnimation
            {
                To = to,
                Duration = new Duration(TimeSpan.FromMilliseconds(240)),
                EasingFunction = new CubicEase { EasingMode = EasingMode.EaseOut },
            };
            Storyboard.SetTarget(anim, KnobShift);
            Storyboard.SetTargetProperty(anim, "X");
            var sb = new Storyboard();
            sb.Children.Add(anim);
            sb.Begin();
        }
        else
        {
            KnobShift.X = to;
        }

        if (_glow is null || _compositor is null) return;
        _glow.StopAnimation("Opacity");
        _glow.Color = (Windows.UI.Color)Application.Current.Resources[busy ? "GlowBusyColor" : "GlowOnColor"];
        if (busy && _ui.AnimationsEnabled)
        {
            var pulse = _compositor.CreateScalarKeyFrameAnimation();
            pulse.InsertKeyFrame(0f, 0.15f);
            pulse.InsertKeyFrame(0.5f, 0.85f);
            pulse.InsertKeyFrame(1f, 0.15f);
            pulse.Duration = TimeSpan.FromMilliseconds(1400);
            pulse.IterationBehavior = AnimationIterationBehavior.Forever;
            _glow.StartAnimation("Opacity", pulse);
        }
        else
        {
            _glow.Opacity = on ? 0.6f : busy ? 0.5f : 0f;
        }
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

    private void OnPower(object sender, RoutedEventArgs e)
    {
        // The service decides the state; the switch follows the next status, not the click.
        GateSwitch.IsChecked = _switchState is UiState.Connected or UiState.Connecting;
        _ = _app.ToggleConnectionAsync();
    }

    private void OnSwitchEnter(object sender, PointerRoutedEventArgs e) => SetHover(true);
    private void OnSwitchExit(object sender, PointerRoutedEventArgs e) => SetHover(false);

    private void SetHover(bool hover)
    {
        _hover = hover;
        if (_switchState is not (UiState.Connected or UiState.Connecting))
            Track.Fill = Brush(_hover ? "TrackOffHoverBrush" : "TrackOffBrush");
    }
    private void OnSettings(object sender, RoutedEventArgs e) => _app.ShowSettings();
    private void OnRetry(object sender, RoutedEventArgs e) => _app.ServiceRetry();
    private void OnTipClosed(InfoBar sender, InfoBarClosedEventArgs args) => _app.DismissTrayTip();

    private void OnMode(object sender, RoutedEventArgs e)
    {
        var all = sender == ModeAllButton;
        ModeIranButton.IsChecked = !all; // pills behave like radio buttons
        ModeAllButton.IsChecked = all;
        if (!_syncing && all != _app.View.ModeAll) _ = _app.SetModeAsync(all);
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
