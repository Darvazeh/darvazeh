using System;
using System.Linq;
using Darvazeh.Logic;
using Darvazeh.Services;
using Microsoft.UI.Windowing;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Windows.ApplicationModel.DataTransfer;
using Windows.Graphics;

namespace Darvazeh.Views;

public sealed partial class SettingsWindow : Window
{
    private const string RepoUrl = "https://github.com/darvazeh/darvazeh";

    private readonly App _app;
    private bool _syncing;
    private string _serversSig = "";

    public SettingsWindow(App app)
    {
        _app = app;
        InitializeComponent();
        ExtendsContentIntoTitleBar = true;
        SetTitleBar(TitleBar);
        AppWindow.SetIcon(System.IO.Path.Combine(AppContext.BaseDirectory, "Assets", "app.ico"));
        AppWindow.Title = "تنظیمات دروازه";

        var hwnd = WinRT.Interop.WindowNative.GetWindowHandle(this);
        var scale = Native.Scale(hwnd);
        AppWindow.Resize(new SizeInt32((int)(880 * scale), (int)(640 * scale)));
        if (AppWindow.Presenter is OverlappedPresenter p) p.PreferredMinimumWidth = (int)(560 * scale);
        var area = DisplayArea.GetFromWindowId(AppWindow.Id, DisplayAreaFallback.Primary).WorkArea;
        AppWindow.Move(new PointInt32(area.X + (area.Width - AppWindow.Size.Width) / 2, area.Y + (area.Height - AppWindow.Size.Height) / 2));

        VersionText.Text = "نسخه‌ی " + Text.Ltr(app.Version);
        NotifySwitch.IsOn = app.Settings.Notifications;
        StartupSwitch.IsOn = Startup.IsEnabled;

        Update(app.View);
        app.ViewChanged += Update;
        Closed += (_, _) => app.ViewChanged -= Update;
    }

    public bool IsShown => AppWindow.IsVisible;

    public void Open(string page)
    {
        var item = Nav.MenuItems.OfType<NavigationViewItem>().FirstOrDefault(i => (string)i.Tag == page)
                   ?? (NavigationViewItem)Nav.MenuItems[0];
        Nav.SelectedItem = item;
        ShowPage(page);
        AppWindow.Show();
        Activate();
    }

    private void OnNav(NavigationView sender, NavigationViewSelectionChangedEventArgs args)
    {
        if (args.SelectedItem is NavigationViewItem { Tag: string tag }) ShowPage(tag);
    }

    private void ShowPage(string tag)
    {
        GeneralPage.Visibility = tag == "general" ? Visibility.Visible : Visibility.Collapsed;
        ServersPage.Visibility = tag == "servers" ? Visibility.Visible : Visibility.Collapsed;
        AdvancedPage.Visibility = tag == "advanced" ? Visibility.Visible : Visibility.Collapsed;
        AboutPage.Visibility = tag == "about" ? Visibility.Visible : Visibility.Collapsed;
    }

    private void Update(View v)
    {
        _syncing = true;
        ModeButtons.SelectedIndex = v.ModeAll ? 1 : 0;
        ModeButtons.IsEnabled = v.CanControl;
        AutoSwitch.IsOn = v.AutoConnect;
        AutoSwitch.IsEnabled = v.CanControl;

        ListCard.Header = v.State == UiState.Offline ? "سرویس در دسترس نیست" : v.ServersTitle;
        ListCard.Description = v.PoolAge;
        UpdateButton.IsEnabled = v.CanControl && !v.Updating;
        ServersHint.Text = v.State == UiState.Connected
            ? "برای استفاده از یک سرور، رویش کلیک کن."
            : "سرورها بر اساس سرعت مرتب شده‌اند. بعد از اتصال می‌توانی یکی را انتخاب کنی.";

        var sig = string.Join("|", v.Servers.Select(s => s.Url + s.Current + s.Latency));
        if (sig != _serversSig)
        {
            _serversSig = sig;
            ServerList.Items.Clear();
            foreach (var s in v.Servers) ServerList.Items.Add(Row(s));
            ServerList.SelectedIndex = v.Servers.ToList().FindIndex(s => s.Current);
        }
        _syncing = false;
    }

    private static ListViewItem Row(ServerRow s)
    {
        var grid = new Grid { ColumnSpacing = 12, Padding = new Thickness(4, 6, 4, 6) };
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        var text = new StackPanel();
        text.Children.Add(new TextBlock { Text = s.Title, Style = (Style)Application.Current.Resources["BodyStrongTextBlockStyle"] });
        text.Children.Add(new TextBlock
        {
            Text = s.Subtitle,
            Style = (Style)Application.Current.Resources["CaptionTextBlockStyle"],
            Foreground = (Microsoft.UI.Xaml.Media.Brush)Application.Current.Resources["TextFillColorSecondaryBrush"],
        });
        var latency = new TextBlock { Text = s.Latency, VerticalAlignment = VerticalAlignment.Center };
        Grid.SetColumn(latency, 1);
        grid.Children.Add(text);
        grid.Children.Add(latency);
        var item = new ListViewItem { Content = grid, Tag = s.Url };
        Microsoft.UI.Xaml.Automation.AutomationProperties.SetName(item, $"{s.Title}، {s.Latency}");
        return item;
    }

    // -------------------------------------------------------------- actions

    private void OnMode(object sender, SelectionChangedEventArgs e)
    {
        if (_syncing || ModeButtons.SelectedIndex < 0) return;
        var all = ModeButtons.SelectedIndex == 1;
        if (all != _app.View.ModeAll) _ = _app.SetModeAsync(all);
    }

    private void OnAuto(object sender, RoutedEventArgs e)
    {
        if (!_syncing && AutoSwitch.IsOn != _app.View.AutoConnect) _ = _app.SetAutoConnectAsync(AutoSwitch.IsOn);
    }

    private void OnStartup(object sender, RoutedEventArgs e)
    {
        if (StartupSwitch.IsOn == Startup.IsEnabled) return;
        var now = _app.SetStartup(StartupSwitch.IsOn);
        if (now != StartupSwitch.IsOn) StartupSwitch.IsOn = now;
    }

    private void OnNotify(object sender, RoutedEventArgs e) => _app.SetNotifications(NotifySwitch.IsOn);

    private void OnUpdate(object sender, RoutedEventArgs e) => _ = _app.UpdateListAsync();

    private void OnServerClick(object sender, ItemClickEventArgs e)
    {
        if (_app.View.State != UiState.Connected)
        {
            ServersHint.Text = "اول وصل شو، بعد سرور را انتخاب کن.";
            return;
        }
        var item = ServerList.ContainerFromItem(e.ClickedItem) as ListViewItem ?? e.ClickedItem as ListViewItem;
        if (item?.Tag is string url) _ = _app.UseAsync(url);
    }

    private void OnAddChanged(object sender, TextChangedEventArgs e) => AddError.Visibility = Visibility.Collapsed;

    private async void OnAdd(object sender, RoutedEventArgs e)
    {
        var url = AddBox.Text.Trim();
        if (!Text.IsServerUrl(url))
        {
            ShowAddError("آدرس باید مثل socks5://1.2.3.4:1080 باشد (socks4:// و http:// هم قبول است).");
            return;
        }
        if (!_app.View.CanControl)
        {
            ShowAddError("سرویس در دسترس نیست؛ چند ثانیه بعد دوباره امتحان کن.");
            return;
        }
        AddButton.IsEnabled = false;
        var ok = await _app.AddServerAsync(url);
        AddButton.IsEnabled = true;
        if (ok) AddBox.Text = "";
        else ShowAddError("سرویس این آدرس را قبول نکرد. درستی‌اش را چک کن.");
    }

    private void ShowAddError(string text)
    {
        AddError.Text = text;
        AddError.Visibility = Visibility.Visible;
        AddBox.Focus(FocusState.Programmatic);
    }

    private async void OnCopyLog(object sender, RoutedEventArgs e)
    {
        var lines = await _app.Api.LogAsync(0);
        var p = new DataPackage();
        p.SetText(string.Join(Environment.NewLine, lines));
        Clipboard.SetContent(p);
    }

    private void OnOpenLogs(object sender, RoutedEventArgs e) => _app.OpenLogFolder();
    private void OnRetry(object sender, RoutedEventArgs e) => _app.ServiceRetry();
    private void OnRepo(object sender, RoutedEventArgs e) => _app.OpenUrl(RepoUrl);
    private void OnIssue(object sender, RoutedEventArgs e) => _app.OpenUrl(RepoUrl + "/issues/new/choose");
    private void OnPrivacy(object sender, RoutedEventArgs e) => _app.OpenUrl(RepoUrl + "/blob/main/PRIVACY.md");
}
