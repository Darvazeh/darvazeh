using System;
using System.Collections.Generic;
using System.Globalization;
using System.Text;

namespace Darvazeh.Logic;

/// <summary>Formatting rules from docs/design.md.</summary>
public static class Text
{
    private const char Lri = '⁦', Pdi = '⁩';

    /// <summary>Wraps Latin text (IPs, URLs, numbers with units) in a left-to-right isolate.</summary>
    public static string Ltr(string s) => Lri + s + Pdi;

    /// <summary>Persian digits for counts inside Persian sentences.</summary>
    public static string Fa(long n) => Fa(n.ToString(CultureInfo.InvariantCulture));

    public static string Fa(string s)
    {
        var b = new StringBuilder(s.Length);
        foreach (var c in s) b.Append(c is >= '0' and <= '9' ? (char)('۰' + (c - '0')) : c);
        return b.ToString();
    }

    /// <summary>Latency in seconds shown as milliseconds.</summary>
    public static string Millis(double seconds) =>
        ((int)Math.Round(seconds * 1000, MidpointRounding.AwayFromZero)).ToString(CultureInfo.InvariantCulture) + " ms";

    public static string Bytes(long n)
    {
        double f = n;
        string[] units = ["B", "KB", "MB", "GB"];
        foreach (var u in units)
        {
            if (f < 1024 || u == "GB")
                return u == "B" ? $"{n} B" : f.ToString("0.0", CultureInfo.InvariantCulture) + " " + u;
            f /= 1024;
        }
        return "";
    }

    public static string Duration(TimeSpan t)
    {
        if (t < TimeSpan.Zero) t = TimeSpan.Zero;
        var h = (int)t.TotalHours;
        return h > 0 ? $"{h}:{t.Minutes:00}:{t.Seconds:00}" : $"{t.Minutes:00}:{t.Seconds:00}";
    }

    private static readonly Dictionary<string, string> Cities = new(StringComparer.OrdinalIgnoreCase)
    {
        ["tehran"] = "تهران", ["mashhad"] = "مشهد", ["isfahan"] = "اصفهان", ["esfahan"] = "اصفهان",
        ["karaj"] = "کرج", ["shiraz"] = "شیراز", ["tabriz"] = "تبریز", ["qom"] = "قم", ["ahvaz"] = "اهواز",
        ["kermanshah"] = "کرمانشاه", ["urmia"] = "ارومیه", ["rasht"] = "رشت", ["zahedan"] = "زاهدان",
        ["kerman"] = "کرمان", ["hamadan"] = "همدان", ["yazd"] = "یزد", ["ardabil"] = "اردبیل",
        ["bandar abbas"] = "بندرعباس", ["arak"] = "اراک", ["zanjan"] = "زنجان", ["sanandaj"] = "سنندج",
        ["qazvin"] = "قزوین", ["khorramabad"] = "خرم‌آباد", ["gorgan"] = "گرگان", ["sari"] = "ساری",
        ["semnan"] = "سمنان", ["bushehr"] = "بوشهر", ["birjand"] = "بیرجند", ["ilam"] = "ایلام",
        ["yasuj"] = "یاسوج", ["bojnurd"] = "بجنورد", ["babol"] = "بابل", ["kish"] = "کیش",
    };

    /// <summary>Common Iranian cities in Persian; others as given, left to right; empty stays empty.</summary>
    public static string City(string? name)
    {
        if (string.IsNullOrWhiteSpace(name)) return "";
        return Cities.TryGetValue(name.Trim(), out var fa) ? fa : Ltr(name.Trim());
    }

    /// <summary>"socks5://1.2.3.4:1080" → "1.2.3.4:1080".</summary>
    public static string Host(string url)
    {
        var i = url.IndexOf("://", StringComparison.Ordinal);
        return i >= 0 ? url[(i + 3)..] : url;
    }

    /// <summary>Whether s looks like a server /api/add accepts.</summary>
    public static bool IsServerUrl(string? s)
    {
        if (string.IsNullOrEmpty(s)) return false;
        foreach (var p in new[] { "socks5://", "socks4://", "http://" })
            if (s.StartsWith(p, StringComparison.Ordinal) && s.Length > p.Length && s.IndexOfAny([' ', '\t', '\r', '\n']) < 0)
                return true;
        return false;
    }

    /// <summary>How old the server list is, in words.</summary>
    public static string PoolAge(double hours, bool updating, int count)
    {
        if (updating) return "در حال به‌روزرسانی…";
        if (hours > 1e8 || count == 0) return "لیست هنوز دانلود نشده";
        if (hours < 0.02) return "به‌روز شده: همین الان";
        if (hours < 1) return $"به‌روز شده: {Fa((long)Math.Round(hours * 60))} دقیقه پیش";
        return $"به‌روز شده: {Fa(hours.ToString("0.#", CultureInfo.InvariantCulture))} ساعت پیش";
    }
}
