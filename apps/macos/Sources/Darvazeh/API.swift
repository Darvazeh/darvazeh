import Foundation

/// Answer of GET /api/status (docs/api.md). Fields the service may add later are ignored.
struct Status: Decodable, Equatable {
    struct Exit: Decodable, Equatable {
        var exitIP: String?
        var city: String?
        var isp: String?
        var latency: Double?

        enum CodingKeys: String, CodingKey {
            case exitIP = "exit_ip", city, isp, latency
        }
    }

    struct Server: Decodable, Equatable, Identifiable, Hashable {
        var url: String
        var city: String?
        var isp: String?
        var latency: Double?
        var id: String { url }
    }

    struct Progress: Decodable, Equatable {
        var done: Int
        var total: Int
        var message: String

        init(done: Int, total: Int, message: String) {
            self.done = done
            self.total = total
            self.message = message
        }

        /// The service sends `[done, total, message]`.
        init(from decoder: Decoder) throws {
            var c = try decoder.unkeyedContainer()
            done = (try? c.decode(Int.self)) ?? 0
            total = (try? c.decode(Int.self)) ?? 0
            message = (try? c.decode(String.self)) ?? ""
        }

        var fraction: Double? { total > 0 ? Double(done) / Double(total) : nil }
    }

    enum State: String, Decodable {
        case disconnected, connecting, connected
    }

    var state: State
    var mode: String
    var autoConnect: Bool
    var since: Double
    var current: String?
    var exit: Exit?
    var bytesUp: Int64
    var bytesDown: Int64
    var connections: Int
    var progress: Progress?
    var updating: Bool
    var poolAgeHours: Double
    var servers: [Server]
    var staleBrowsers: [String]
    var logSeq: Int

    enum CodingKeys: String, CodingKey {
        case state, mode, since, current, exit, connections, progress, updating, servers
        case autoConnect = "auto_connect", bytesUp = "bytes_up", bytesDown = "bytes_down"
        case poolAgeHours = "pool_age_hours", staleBrowsers = "stale_browsers", logSeq = "log_seq"
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        state = (try? c.decode(State.self, forKey: .state)) ?? .disconnected
        mode = (try? c.decode(String.self, forKey: .mode)) ?? "iran"
        autoConnect = (try? c.decode(Bool.self, forKey: .autoConnect)) ?? false
        since = (try? c.decode(Double.self, forKey: .since)) ?? 0
        current = try? c.decodeIfPresent(String.self, forKey: .current)
        exit = try? c.decodeIfPresent(Exit.self, forKey: .exit)
        bytesUp = (try? c.decode(Int64.self, forKey: .bytesUp)) ?? 0
        bytesDown = (try? c.decode(Int64.self, forKey: .bytesDown)) ?? 0
        connections = (try? c.decode(Int.self, forKey: .connections)) ?? 0
        progress = try? c.decodeIfPresent(Progress.self, forKey: .progress)
        updating = (try? c.decode(Bool.self, forKey: .updating)) ?? false
        poolAgeHours = (try? c.decode(Double.self, forKey: .poolAgeHours)) ?? 1e9
        servers = (try? c.decode([Server].self, forKey: .servers)) ?? []
        staleBrowsers = (try? c.decode([String].self, forKey: .staleBrowsers)) ?? []
        logSeq = (try? c.decode(Int.self, forKey: .logSeq)) ?? 0
    }
}

/// Talks to darvazehd on 127.0.0.1. Never goes through a proxy: the same port is the proxy.
struct APIClient {
    var port: Int

    private static let session: URLSession = {
        let cfg = URLSessionConfiguration.ephemeral
        cfg.connectionProxyDictionary = [:]
        cfg.timeoutIntervalForRequest = 4
        cfg.requestCachePolicy = .reloadIgnoringLocalCacheData
        return URLSession(configuration: cfg)
    }()

    enum Failure: Error { case http(Int) }

    private func request(_ path: String, post: Bool, query: [String: String] = [:]) async throws -> Data {
        var comps = URLComponents()
        comps.scheme = "http"
        comps.host = "127.0.0.1"
        comps.port = port
        comps.path = path
        if !query.isEmpty {
            comps.queryItems = query.map { URLQueryItem(name: $0.key, value: $0.value) }
        }
        var req = URLRequest(url: comps.url!)
        req.httpMethod = post ? "POST" : "GET"
        req.setValue("1", forHTTPHeaderField: "X-Darvazeh")
        if post { req.httpBody = Data() }
        let (data, resp) = try await Self.session.data(for: req)
        let code = (resp as? HTTPURLResponse)?.statusCode ?? 0
        guard code == 200 else { throw Failure.http(code) }
        return data
    }

    func status() async throws -> Status {
        try JSONDecoder().decode(Status.self, from: try await request("/api/status", post: false))
    }

    func log(since: Int) async throws -> [String] {
        try JSONDecoder().decode([String].self,
                                 from: try await request("/api/log", post: false, query: ["since": String(since)]))
    }

    @discardableResult
    func post(_ action: String, _ query: [String: String] = [:]) async throws -> Bool {
        struct OK: Decodable { var ok: Bool }
        let data = try await request("/api/" + action, post: true, query: query)
        return (try? JSONDecoder().decode(OK.self, from: data).ok) ?? false
    }
}
