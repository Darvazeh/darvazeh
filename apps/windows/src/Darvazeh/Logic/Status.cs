using System.Collections.Generic;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace Darvazeh.Logic;

/// <summary>Where traffic leaves Iran (docs/api.md).</summary>
public sealed class ExitInfo
{
    [JsonPropertyName("exit_ip")] public string? ExitIp { get; set; }
    [JsonPropertyName("city")] public string? City { get; set; }
    [JsonPropertyName("isp")] public string? Isp { get; set; }
    [JsonPropertyName("latency")] public double Latency { get; set; }
}

/// <summary>One tested Iranian proxy.</summary>
public sealed class ServerInfo
{
    [JsonPropertyName("url")] public string Url { get; set; } = "";
    [JsonPropertyName("city")] public string? City { get; set; }
    [JsonPropertyName("isp")] public string? Isp { get; set; }
    [JsonPropertyName("latency")] public double Latency { get; set; }
}

/// <summary>The answer of GET /api/status. Fields are only ever added.</summary>
public sealed class Status
{
    [JsonPropertyName("state")] public string State { get; set; } = "disconnected";
    [JsonPropertyName("mode")] public string Mode { get; set; } = "iran";
    [JsonPropertyName("auto_connect")] public bool AutoConnect { get; set; }
    [JsonPropertyName("since")] public double Since { get; set; }
    [JsonPropertyName("current")] public string? Current { get; set; }
    [JsonPropertyName("exit")] public ExitInfo? Exit { get; set; }
    [JsonPropertyName("bytes_up")] public long BytesUp { get; set; }
    [JsonPropertyName("bytes_down")] public long BytesDown { get; set; }
    [JsonPropertyName("connections")] public int Connections { get; set; }
    /// <summary>[done, total, message] while connecting or updating, else null.</summary>
    [JsonPropertyName("progress")] public List<JsonElement>? Progress { get; set; }
    [JsonPropertyName("updating")] public bool Updating { get; set; }
    [JsonPropertyName("pool_age_hours")] public double PoolAgeHours { get; set; } = 1e9;
    [JsonPropertyName("servers")] public List<ServerInfo>? Servers { get; set; }
    [JsonPropertyName("stale_browsers")] public List<string>? StaleBrowsers { get; set; }
    [JsonPropertyName("log_seq")] public int LogSeq { get; set; }

    public bool IsConnected => State == "connected";
    public bool IsConnecting => State == "connecting";

    /// <summary>Progress as (done, total, message), or null.</summary>
    public (int Done, int Total, string Message)? ProgressInfo
    {
        get
        {
            if (Progress is not { Count: 3 }) return null;
            int Num(JsonElement e) => e.ValueKind == JsonValueKind.Number ? (int)e.GetDouble() : 0;
            var msg = Progress[2].ValueKind == JsonValueKind.String ? Progress[2].GetString() ?? "" : "";
            return (Num(Progress[0]), Num(Progress[1]), msg);
        }
    }
}

[JsonSerializable(typeof(Status))]
[JsonSerializable(typeof(OkAnswer))]
[JsonSerializable(typeof(List<string>))]
[JsonSerializable(typeof(AppSettings))]
internal sealed partial class Json : JsonSerializerContext;

public sealed class OkAnswer
{
    [JsonPropertyName("ok")] public bool Ok { get; set; }
}
