using Microsoft.Win32;

namespace Darvazeh.Services;

/// <summary>
/// "Open Darvazeh at login" through the per-user Run key: the unpackaged
/// equivalent of StartupTask, no administrator rights needed (docs/design.md).
/// </summary>
public static class Startup
{
    private const string RunKey = @"Software\Microsoft\Windows\CurrentVersion\Run";
    private const string Name = "Darvazeh";

    public static bool IsEnabled
    {
        get
        {
            using var k = Registry.CurrentUser.OpenSubKey(RunKey);
            return k?.GetValue(Name) is string;
        }
    }

    public static void Set(bool on, string exe)
    {
        using var k = Registry.CurrentUser.CreateSubKey(RunKey, writable: true);
        if (on) k.SetValue(Name, $"\"{exe}\" --background");
        else k.DeleteValue(Name, throwOnMissingValue: false);
    }
}
