using System;
using System.IO;
using System.Linq;
using System.Threading;
using Darvazeh.Logic;
using Darvazeh.Services;
using Microsoft.UI.Dispatching;
using Microsoft.UI.Xaml;

namespace Darvazeh;

/// <summary>
///   Darvazeh.exe               open the flyout and run in the tray
///   Darvazeh.exe --background  run in the tray only (the login entry uses this)
///   Darvazeh.exe --settings    also open Settings
///   Darvazeh.exe --uninstall   undo every system change (the uninstaller runs this)
/// </summary>
public static class Program
{
    internal const int Port = 8899;
    internal const string ShowEventName = @"Local\Darvazeh.Show";

    [STAThread]
    public static int Main(string[] args)
    {
        if (args.Contains("--uninstall"))
            return Uninstall();

        // One copy per user. Starting it again opens the running copy's flyout.
        using var mutex = new Mutex(true, @"Local\Darvazeh.App", out var first);
        if (!first)
        {
            try
            {
                using var ev = EventWaitHandle.OpenExisting(ShowEventName);
                ev.Set();
            }
            catch (WaitHandleCannotBeOpenedException) { }
            return 0;
        }

        WinRT.ComWrappersSupport.InitializeComWrappers();
        Application.Start(p =>
        {
            var context = new DispatcherQueueSynchronizationContext(DispatcherQueue.GetForCurrentThread());
            SynchronizationContext.SetSynchronizationContext(context);
            _ = new App(background: args.Contains("--background"), settings: args.Contains("--settings"));
        });
        return 0;
    }

    internal static string DataDir => Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "Darvazeh");

    /// <summary>Restores the proxy setting and Firefox, and removes the login entry.</summary>
    private static int Uninstall()
    {
        using var api = new ApiClient(Port);
        var host = ServiceHost.NextToApp(Port, api, _ => { });
        Startup.Set(false, Environment.ProcessPath ?? "");
        var pac = host.Run("pac uninstall");
        var ff = host.Run("firefox uninstall");
        return pac == 0 && ff == 0 ? 0 : 1;
    }
}
