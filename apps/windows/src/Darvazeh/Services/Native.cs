using System;
using System.Runtime.InteropServices;

namespace Darvazeh.Services;

internal static partial class Native
{
    [LibraryImport("user32.dll")]
    internal static partial uint GetDpiForWindow(IntPtr hwnd);

    [LibraryImport("user32.dll")]
    [return: MarshalAs(UnmanagedType.Bool)]
    internal static partial bool SetForegroundWindow(IntPtr hwnd);

    /// <summary>Scale factor of the monitor the window is on (1.0 at 96 DPI).</summary>
    internal static double Scale(IntPtr hwnd)
    {
        var dpi = GetDpiForWindow(hwnd);
        return dpi == 0 ? 1.0 : dpi / 96.0;
    }
}
