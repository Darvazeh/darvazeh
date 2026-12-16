using System;
using System.Diagnostics;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using Darvazeh.Logic;

namespace Darvazeh.Services;

/// <summary>
/// Runs darvazehd.exe (next to Darvazeh.exe) hidden in the background,
/// restarts it if it stops, and stops it on quit. If another darvazehd already
/// answers on the port, it is used and left alone.
/// </summary>
public sealed class ServiceHost(string exe, int port, ApiClient api, Action<string> log)
{
    private Process? _proc;
    private DateTime _started;
    private int _busy;

    public string Exe { get; } = exe;

    public static ServiceHost NextToApp(int port, ApiClient api, Action<string> log) =>
        new(Path.Combine(AppContext.BaseDirectory, "darvazehd.exe"), port, api, log);

    /// <summary>Starts darvazehd unless it answers or was started a moment ago.</summary>
    public async Task EnsureAsync()
    {
        if (Interlocked.Exchange(ref _busy, 1) == 1) return;
        try { await EnsureOnceAsync(); }
        finally { Volatile.Write(ref _busy, 0); }
    }

    private async Task EnsureOnceAsync()
    {
        if (await api.StatusAsync() is not null) return;
        if (_proc is { HasExited: false })
        {
            if (DateTime.UtcNow - _started < TimeSpan.FromSeconds(10)) return; // still starting
            try { _proc.Kill(); } catch (InvalidOperationException) { }
        }
        try
        {
            _proc = Process.Start(Info(""));
            _started = DateTime.UtcNow;
            log($"started darvazehd (pid {_proc?.Id})");
        }
        catch (Exception e) when (e is System.ComponentModel.Win32Exception or InvalidOperationException)
        {
            log($"start {Exe}: {e.Message}");
        }
    }

    /// <summary>Runs a one-shot command such as "pac install" and waits for it.</summary>
    public int Run(string args)
    {
        try
        {
            using var p = Process.Start(Info(args));
            if (p is null) return -1;
            var err = p.StandardError.ReadToEnd();
            p.WaitForExit(15000);
            if (p.ExitCode != 0) log($"darvazehd {args}: {err.Trim()}");
            return p.ExitCode;
        }
        catch (Exception e) when (e is System.ComponentModel.Win32Exception or InvalidOperationException)
        {
            log($"darvazehd {args}: {e.Message}");
            return -1;
        }
    }

    /// <summary>Stops the darvazehd this app started. Browsers then go DIRECT.</summary>
    public void Stop()
    {
        if (_proc is not { HasExited: false }) return;
        try
        {
            _proc.Kill();
            _proc.WaitForExit(3000);
        }
        catch (InvalidOperationException) { }
    }

    private ProcessStartInfo Info(string command) => new(Exe)
    {
        Arguments = $"-port {port} {command}".Trim(),
        CreateNoWindow = true,
        UseShellExecute = false,
        RedirectStandardError = command.Length > 0,
        WorkingDirectory = Path.GetDirectoryName(Exe)!,
    };
}
