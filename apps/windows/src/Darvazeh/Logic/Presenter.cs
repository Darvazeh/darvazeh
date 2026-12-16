using System;
using System.Collections.Generic;
using System.Linq;

namespace Darvazeh.Logic;

/// <summary>The five states of docs/design.md.</summary>
public enum UiState { Offline, Disconnected, Connecting, Connected }

/// <summary>Which tray icon to show. Off has a light and a dark glyph for the taskbar theme.</summary>
public enum TrayGlyph { Off, Busy, On }

public sealed record ServerRow(string Url, string Title, string Subtitle, string Latency, bool Current);

/// <summary>Everything the tray, flyout and settings show for one /api/status answer.</summary>
public sealed record View
{
    public UiState State { get; init; }
    public TrayGlyph Glyph { get; init; }
    public string Title { get; init; } = "";
    public string Line { get; init; } = "";
    public string Tooltip { get; init; } = "";
    public string PowerLabel { get; init; } = "";
    public bool CanControl { get; init; }
    public bool ShowProgress { get; init; }
    /// <summary>0–100, or null for an indeterminate bar.</summary>
    public double? ProgressPercent { get; init; }
    public bool ModeAll { get; init; }
    public bool AutoConnect { get; init; }
    public string Location { get; init; } = "";
    public string ExitIp { get; init; } = "";
    public string Isp { get; init; } = "";
    public string Ping { get; init; } = "";
    public string Down { get; init; } = "";
    public string Up { get; init; } = "";
    public string Uptime { get; init; } = "";
    public string Current { get; init; } = "";
    public IReadOnlyList<ServerRow> Servers { get; init; } = [];
    public string ServersTitle { get; init; } = "";
    public string PoolAge { get; init; } = "";
    public bool Updating { get; init; }
    public string? StaleBrowser { get; init; }
}

public static class Presenter
{
    public const string ModeIranLine = "سایت‌های ایرانی از ایران باز می‌شوند، بقیه مستقیم.";
    public const string ModeAllLine = "همه‌ی ترافیک از ایران رد می‌شود.";

    /// <param name="st">The status, or null when the service does not answer.</param>
    /// <param name="now">Current time, for the time connected.</param>
    /// <param name="pendingConnect">The user just pressed connect; show "connecting" before the service says so.</param>
    public static View Make(Status? st, DateTimeOffset now, bool pendingConnect = false)
    {
        if (st is null)
        {
            return new View
            {
                State = UiState.Offline, Glyph = TrayGlyph.Off,
                Title = "سرویس در دسترس نیست",
                Line = "در حال راه‌اندازی دوباره‌ی سرویس پس‌زمینه…",
                Tooltip = "دروازه: سرویس در دسترس نیست",
                PowerLabel = "اتصال", ShowProgress = true,
                ServersTitle = "سرورها", PoolAge = "",
            };
        }

        var state = st.State switch
        {
            "connected" => UiState.Connected,
            "connecting" => UiState.Connecting,
            _ => pendingConnect ? UiState.Connecting : UiState.Disconnected,
        };
        var servers = st.Servers ?? [];
        var progress = st.ProgressInfo;
        var showProgress = state == UiState.Connecting || (st.Updating && progress is not null);

        var v = new View
        {
            State = state,
            CanControl = true,
            ModeAll = st.Mode == "all",
            AutoConnect = st.AutoConnect,
            Updating = st.Updating,
            ShowProgress = showProgress,
            ProgressPercent = progress is { Total: > 0 } p ? 100.0 * p.Done / p.Total : null,
            StaleBrowser = st.StaleBrowsers is { Count: > 0 } sb ? sb[0] : null,
            ServersTitle = servers.Count > 0 ? $"{Text.Fa(servers.Count)} سرور ایرانیِ سالم" : "هنوز سروری پیدا نشده",
            PoolAge = Text.PoolAge(st.PoolAgeHours, st.Updating, servers.Count),
            Servers = servers.Select(s => new ServerRow(
                s.Url,
                (Text.City(s.City) is { Length: > 0 } c ? c : "ایران") + (s.Url == st.Current ? " · در حال استفاده" : ""),
                Text.Ltr(Text.Host(s.Url)) + (string.IsNullOrEmpty(s.Isp) ? "" : " · " + s.Isp),
                Text.Ltr(Text.Millis(s.Latency)),
                s.Url == st.Current)).ToList(),
        };

        string ProgressLine(string fallback)
        {
            if (progress is not { } p) return fallback;
            return p.Total > 0 ? $"{p.Message} ({Text.Fa(p.Done)} از {Text.Fa(p.Total)})" : p.Message;
        }

        switch (state)
        {
            case UiState.Connected:
            {
                var city = Text.City(st.Exit?.City);
                if (city.Length == 0) city = "ایران";
                return v with
                {
                    Glyph = TrayGlyph.On,
                    Title = "متصل · IP ایران",
                    Line = v.ModeAll ? ModeAllLine : ModeIranLine,
                    Tooltip = "دروازه: متصل · " + city,
                    PowerLabel = "قطع اتصال",
                    Location = "ایران · " + city,
                    ExitIp = st.Exit?.ExitIp ?? "",
                    Isp = string.IsNullOrEmpty(st.Exit?.Isp) ? "—" : st.Exit!.Isp!,
                    Ping = Text.Millis(st.Exit?.Latency ?? 0),
                    Down = Text.Bytes(st.BytesDown),
                    Up = Text.Bytes(st.BytesUp),
                    Uptime = st.Since > 0 ? Text.Duration(now - DateTimeOffset.FromUnixTimeMilliseconds((long)(st.Since * 1000))) : "—",
                    Current = st.Current ?? "",
                };
            }
            case UiState.Connecting:
                return v with
                {
                    Glyph = TrayGlyph.Busy,
                    Title = "در حال اتصال…",
                    Line = ProgressLine("در حال پیدا کردن بهترین سرور…"),
                    Tooltip = "دروازه: در حال اتصال…",
                    PowerLabel = "لغو اتصال",
                };
            default:
                return v with
                {
                    Glyph = TrayGlyph.Off,
                    Title = "وصل نیستید",
                    Line = st.Updating ? ProgressLine("در حال به‌روزرسانی لیست…") : "برای اتصال، دکمه را بزن.",
                    Tooltip = "دروازه: وصل نیستید",
                    PowerLabel = "اتصال",
                };
        }
    }

    /// <summary>
    /// What to tell the user about a change they did not see (docs/design.md):
    /// a connection made in the background, or a disconnect they did not ask for.
    /// </summary>
    public static string? Notification(View before, View after, bool userAskedDisconnect, bool windowVisible)
    {
        if (windowVisible) return null;
        if (before.State != UiState.Connected && after.State == UiState.Connected)
            return "متصل شدید · " + after.Location;
        if (before.State == UiState.Connected && after.State is UiState.Disconnected or UiState.Offline && !userAskedDisconnect)
            return "اتصال قطع شد. سایت‌ها فعلاً مستقیم باز می‌شوند.";
        return null;
    }
}
