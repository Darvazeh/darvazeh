using System;
using System.Collections.Generic;
using System.IO;
using System.Windows.Input;
using Darvazeh.Logic;
using Darvazeh.Services;
using H.NotifyIcon;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;

namespace Darvazeh.Views;

/// <summary>
/// The icon in the notification area. Left click opens the flyout, right click
/// a menu: Open, Connect/Disconnect, mode, Settings, Quit (docs/design.md).
/// Off, on and connecting differ in shape; "off" follows the taskbar theme.
/// </summary>
public sealed class TrayController : IDisposable
{
    private readonly App _app;
    private readonly TaskbarIcon _icon;
    private readonly MenuFlyoutItem _state, _power;
    private readonly RadioMenuFlyoutItem _modeIran, _modeAll;
    private readonly Dictionary<string, System.Drawing.Icon> _icons = [];
    private string _iconName = "";
    private bool _syncing;

    public TrayController(App app)
    {
        _app = app;
        _state = new MenuFlyoutItem { IsEnabled = false };
        _power = new MenuFlyoutItem { Command = new Relay(() => _ = app.ToggleConnectionAsync()), Icon = new FontIcon { Glyph = "" } };
        _modeIran = new RadioMenuFlyoutItem { Text = "فقط سایت‌های ایرانی", GroupName = "mode", IsChecked = true };
        _modeAll = new RadioMenuFlyoutItem { Text = "همه‌ی ترافیک", GroupName = "mode" };
        _modeIran.Click += (_, _) => { if (!_syncing) _ = app.SetModeAsync(false); };
        _modeAll.Click += (_, _) => { if (!_syncing) _ = app.SetModeAsync(true); };

        var menu = new MenuFlyout
        {
            Items =
            {
                new MenuFlyoutItem { Text = "باز کردن دروازه", Command = new Relay(app.ShowFlyout), Icon = new FontIcon { Glyph = "" } },
                new MenuFlyoutSeparator(),
                _state,
                _power,
                new MenuFlyoutSeparator(),
                _modeIran,
                _modeAll,
                new MenuFlyoutSeparator(),
                new MenuFlyoutItem { Text = "تنظیمات…", Command = new Relay(() => app.ShowSettings()), Icon = new FontIcon { Glyph = "" } },
                new MenuFlyoutItem { Text = "خروج از دروازه", Command = new Relay(app.Quit) },
            },
        };
        // Persian reads right to left, in the menu too.
        var rtl = new Style(typeof(MenuFlyoutPresenter));
        rtl.Setters.Add(new Setter(FrameworkElement.FlowDirectionProperty, FlowDirection.RightToLeft));
        menu.MenuFlyoutPresenterStyle = rtl;

        _icon = new TaskbarIcon
        {
            ToolTipText = "دروازه",
            NoLeftClickDelay = true,
            ContextMenuMode = ContextMenuMode.SecondWindow,
            LeftClickCommand = new Relay(app.ToggleFlyout),
            ContextFlyout = menu,
        };
        Update(app.View);
        _icon.ForceCreate(false);
        app.ViewChanged += Update;
    }

    private void Update(View v)
    {
        _syncing = true;
        _state.Text = v.Tooltip;
        _power.Text = v.PowerLabel;
        _power.IsEnabled = v.CanControl;
        _modeIran.IsChecked = !v.ModeAll;
        _modeAll.IsChecked = v.ModeAll;
        _modeIran.IsEnabled = _modeAll.IsEnabled = v.CanControl;
        _syncing = false;

        _icon.ToolTipText = v.Tooltip;
        var name = v.Glyph switch
        {
            TrayGlyph.On => "on",
            TrayGlyph.Busy => "busy",
            _ => Theme.TaskbarLight ? "off-light" : "off-dark",
        };
        if (name != _iconName)
        {
            _iconName = name;
            _icon.Icon = Load(name);
        }
    }

    private System.Drawing.Icon Load(string name)
    {
        if (!_icons.TryGetValue(name, out var icon))
        {
            icon = new System.Drawing.Icon(Path.Combine(AppContext.BaseDirectory, "Assets", name + ".ico"));
            _icons[name] = icon;
        }
        return icon;
    }

    /// <summary>A Windows notification (shown as a toast on Windows 10 and 11).</summary>
    public void Notify(string message)
    {
        try { _icon.ShowNotification("دروازه", message); }
        catch (Exception e) { _app.Log("notify: " + e.Message); }
    }

    public void Dispose()
    {
        _app.ViewChanged -= Update;
        _icon.Dispose();
        foreach (var i in _icons.Values) i.Dispose();
    }
}

/// <summary>A minimal ICommand.</summary>
public sealed class Relay(Action run) : ICommand
{
    public event EventHandler? CanExecuteChanged { add { } remove { } }
    public bool CanExecute(object? parameter) => true;
    public void Execute(object? parameter) => run();
}
