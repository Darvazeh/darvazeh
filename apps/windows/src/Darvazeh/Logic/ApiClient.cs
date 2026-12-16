using System;
using System.Collections.Generic;
using System.Linq;
using System.Net.Http;
using System.Text.Json;
using System.Threading.Tasks;

namespace Darvazeh.Logic;

/// <summary>
/// Talks to darvazehd over the local API (docs/api.md). The API port is also
/// the proxy browsers use, so requests must never go through a proxy.
/// </summary>
public sealed class ApiClient : IDisposable
{
    private readonly HttpClient _http;

    public ApiClient(int port) : this(new Uri($"http://127.0.0.1:{port}"), new HttpClientHandler { UseProxy = false }) { }

    public ApiClient(Uri baseAddress, HttpMessageHandler handler)
    {
        _http = new HttpClient(handler) { BaseAddress = baseAddress, Timeout = TimeSpan.FromSeconds(3) };
        _http.DefaultRequestHeaders.Add("X-Darvazeh", "1");
    }

    /// <summary>GET /api/status, or null when the service does not answer.</summary>
    public async Task<Status?> StatusAsync()
    {
        try
        {
            using var resp = await _http.GetAsync("/api/status").ConfigureAwait(false);
            if (!resp.IsSuccessStatusCode) return null;
            var body = await resp.Content.ReadAsStringAsync().ConfigureAwait(false);
            return JsonSerializer.Deserialize(body, Json.Default.Status);
        }
        catch (Exception e) when (e is HttpRequestException or TaskCanceledException or JsonException)
        {
            return null;
        }
    }

    /// <summary>Calls a POST endpoint such as "connect" and returns its "ok" field (false on any error).</summary>
    public async Task<bool> PostAsync(string name, params (string Key, string Value)[] args)
    {
        var query = string.Join("&", args.Select(a => $"{Uri.EscapeDataString(a.Key)}={Uri.EscapeDataString(a.Value)}"));
        var path = "/api/" + name + (query.Length > 0 ? "?" + query : "");
        try
        {
            using var resp = await _http.PostAsync(path, null).ConfigureAwait(false);
            if (!resp.IsSuccessStatusCode) return false;
            var body = await resp.Content.ReadAsStringAsync().ConfigureAwait(false);
            return JsonSerializer.Deserialize(body, Json.Default.OkAnswer)?.Ok ?? false;
        }
        catch (Exception e) when (e is HttpRequestException or TaskCanceledException or JsonException)
        {
            return false;
        }
    }

    /// <summary>GET /api/log?since=n: log lines newer than n.</summary>
    public async Task<List<string>> LogAsync(int since)
    {
        try
        {
            var body = await _http.GetStringAsync($"/api/log?since={since}").ConfigureAwait(false);
            return JsonSerializer.Deserialize(body, Json.Default.ListString) ?? [];
        }
        catch (Exception e) when (e is HttpRequestException or TaskCanceledException or JsonException)
        {
            return [];
        }
    }

    public void Dispose() => _http.Dispose();
}
