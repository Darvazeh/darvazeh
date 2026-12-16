using Microsoft.Win32;

namespace Darvazeh.Services;

public static class Theme
{
    private const string Personalize = @"Software\Microsoft\Windows\CurrentVersion\Themes\Personalize";

    /// <summary>Whether the taskbar is light (Windows 10 and 11 default to a dark taskbar).</summary>
    public static bool TaskbarLight
    {
        get
        {
            using var k = Registry.CurrentUser.OpenSubKey(Personalize);
            return k?.GetValue("SystemUsesLightTheme") is int v && v == 1;
        }
    }
}
