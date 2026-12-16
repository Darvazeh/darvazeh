using System;
using System.IO;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace Darvazeh.Logic;

/// <summary>
/// Settings the app keeps itself (docs/design.md "Settings": the "app" rows).
/// Mode and auto-connect live in the service.
/// </summary>
public sealed class AppSettings
{
    [JsonPropertyName("notifications")] public bool Notifications { get; set; } = true;
    [JsonPropertyName("tray_tip_done")] public bool TrayTipDone { get; set; }
    [JsonPropertyName("first_run_done")] public bool FirstRunDone { get; set; }

    [JsonIgnore] public string Path { get; private set; } = "";

    public static AppSettings Load(string path)
    {
        AppSettings s;
        try
        {
            s = JsonSerializer.Deserialize(File.ReadAllText(path), Json.Default.AppSettings) ?? new AppSettings();
        }
        catch (Exception e) when (e is IOException or JsonException or UnauthorizedAccessException)
        {
            s = new AppSettings();
        }
        s.Path = path;
        return s;
    }

    public void Save()
    {
        try
        {
            Directory.CreateDirectory(System.IO.Path.GetDirectoryName(Path)!);
            File.WriteAllText(Path, JsonSerializer.Serialize(this, Json.Default.AppSettings));
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException)
        {
            // Not fatal: the defaults are fine.
        }
    }
}
