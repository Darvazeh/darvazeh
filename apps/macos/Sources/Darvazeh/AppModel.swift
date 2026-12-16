import AppKit
import Foundation
import ServiceManagement
import SwiftUI
import UserNotifications

/// App state: polls the service and sends it commands.
@MainActor
final class AppModel: ObservableObject {
    static let shared = AppModel()

    @Published private(set) var status: Status?
    /// The API did not answer the last poll.
    @Published private(set) var offline = true
    @Published private(set) var logs: [String] = []
    @Published private(set) var downSpeed: Double = 0 // bytes per second
    @Published private(set) var pacInstalled = Service.pacInstalled
    @Published var addError: String?
    @Published var setupError: String?
    @Published private(set) var loginItemStatus: SMAppService.Status = SMAppService.mainApp.status

    @AppStorage("notifications") var notificationsOn = true
    @AppStorage("showSpeed") var showSpeed = false
    @AppStorage("didOnboard") var didOnboard = false
    @AppStorage("askedNotifications") private var askedNotifications = false

    private var client: APIClient { APIClient(port: Service.port) }
    private var poller: Task<Void, Never>?
    private var lastBytes: (bytes: Int64, at: Date)?
    private var userDisconnected = false
    private var userConnected = false
    private var offlineSince: Date?

    private init() {
        poller = Task { [weak self] in
            await Task.detached { Service.ensureRunning() }.value
            while !Task.isCancelled {
                await self?.poll()
                try? await Task.sleep(nanoseconds: 1_000_000_000)
            }
        }
    }

    var state: Status.State? { offline ? nil : status?.state }
    var isConnected: Bool { state == .connected }
    var isBusy: Bool { state == .connecting }

    // MARK: - polling

    func poll() async {
        do {
            let s = try await client.status()
            let previous = offline ? nil : status
            offline = false
            offlineSince = nil
            status = s
            updateSpeed(s)
            if s.logSeq > lastSeq {
                let new = (try? await client.log(since: lastSeq)) ?? []
                lastSeq = s.logSeq
                logs.append(contentsOf: new)
                if logs.count > 300 { logs.removeFirst(logs.count - 300) }
            }
            notifyIfNeeded(from: previous?.state, to: s.state)
        } catch {
            if !offline, status?.state == .connected, !userDisconnected {
                notify(title: L("Disconnected"), body: L("The background service stopped. Restarting it…"))
            }
            offline = true
            downSpeed = 0
            // launchd restarts the service; nudge it if it stays down.
            if offlineSince == nil { offlineSince = Date() }
            if let t = offlineSince, Date().timeIntervalSince(t) > 6 {
                offlineSince = Date()
                await Task.detached { Service.ensureRunning() }.value
            }
        }
        pacInstalled = Service.pacInstalled
        loginItemStatus = SMAppService.mainApp.status
    }

    private var lastSeq = 0

    private func updateSpeed(_ s: Status) {
        let now = Date()
        if let last = lastBytes, now.timeIntervalSince(last.at) > 0.2, s.bytesDown >= last.bytes {
            let v = Double(s.bytesDown - last.bytes) / now.timeIntervalSince(last.at)
            downSpeed = downSpeed * 0.5 + v * 0.5
        } else {
            downSpeed = 0
        }
        lastBytes = (s.bytesDown, now)
        if s.state != .connected { downSpeed = 0 }
    }

    // MARK: - actions

    func toggle() {
        if state == .disconnected { connect() } else { disconnect() }
    }

    func connect() {
        userDisconnected = false
        userConnected = true
        send("connect")
    }

    func disconnect() {
        userDisconnected = true
        send("disconnect")
    }

    func setMode(_ mode: String) { send("mode", ["v": mode]) }
    func setAutoConnect(_ on: Bool) { send("auto_connect", ["v": on ? "1" : "0"]) }
    func use(_ server: Status.Server) { send("use", ["url": server.url]) }
    func updateList() { send("update") }
    func restartBrowser(_ name: String) { send("restart_browser", ["name": name]) }

    /// Adds your own server. Returns true when the service accepted it.
    func add(_ url: String) async -> Bool {
        let ok = (try? await client.post("add", ["url": url.trimmingCharacters(in: .whitespaces)])) ?? false
        addError = ok ? nil : L("Not a valid address. Example: socks5://1.2.3.4:1080")
        return ok
    }

    private func send(_ action: String, _ query: [String: String] = [:]) {
        Task {
            _ = try? await client.post(action, query)
            await poll()
        }
    }

    // MARK: - one-time setup

    /// Points macOS proxy settings at the PAC (asks for an administrator password).
    func installPAC() async {
        let prompt = L("Darvazeh sets your Mac's proxy setting once, so browsers can open Iranian sites through it.")
        let r = await Task.detached { Service.pac("install", prompt: prompt) }.value
        setupError = r.ok ? nil : r.message
        pacInstalled = Service.pacInstalled
    }

    func uninstallPAC() async -> Bool {
        let prompt = L("Darvazeh puts your previous proxy settings back.")
        let r = await Task.detached { Service.pac("uninstall", prompt: prompt) }.value
        setupError = r.ok ? nil : r.message
        pacInstalled = Service.pacInstalled
        return r.ok
    }

    func restartService() {
        Task.detached { Service.restart() }
    }

    // MARK: - login item

    var openAtLogin: Bool {
        get { loginItemStatus == .enabled }
        set {
            do {
                if newValue { try SMAppService.mainApp.register() } else { try SMAppService.mainApp.unregister() }
            } catch {
                NSLog("login item: \(error)")
            }
            loginItemStatus = SMAppService.mainApp.status
        }
    }

    // MARK: - notifications

    private func notifyIfNeeded(from old: Status.State?, to new: Status.State) {
        guard let old, old != new else { return }
        if new == .connected {
            if !askedNotifications {
                askedNotifications = true
                UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound]) { _, _ in }
            }
            // Only when it happened out of sight (auto-connect, connect from elsewhere).
            if !userConnected {
                notify(title: L("Connected · Iranian IP"), body: cityLine)
            }
            userConnected = false
        } else if new == .disconnected, old == .connected, !userDisconnected {
            notify(title: L("Disconnected"), body: L("Your normal connection is in use."))
        }
        if new == .disconnected { userDisconnected = false }
    }

    private var cityLine: String {
        Format.city(status?.exit?.city)
    }

    private func notify(title: String, body: String) {
        guard notificationsOn else { return }
        let content = UNMutableNotificationContent()
        content.title = title
        content.body = body
        UNUserNotificationCenter.current().add(
            UNNotificationRequest(identifier: UUID().uuidString, content: content, trigger: nil))
    }

    // MARK: - quit and uninstall

    func quit(stopService: Bool) {
        if stopService {
            Service.stop()
        }
        NSApp.terminate(nil)
    }

    /// Removes everything Darvazeh changed, moves the app to the Trash and quits.
    func uninstall() async {
        _ = try? await client.post("disconnect")
        if Service.pacInstalled {
            guard await uninstallPAC() else { return }
        }
        await Task.detached {
            _ = Service.darvazehd(["firefox", "uninstall"])
            Service.removeAgent()
        }.value
        try? await SMAppService.mainApp.unregister()
        NSWorkspace.shared.recycle([Bundle.main.bundleURL]) { _, _ in
            Task { @MainActor in NSApp.terminate(nil) }
        }
    }
}

/// The string for key in the app's language (Resources/<lang>.lproj/Localizable.strings).
/// Keys are the English text, so English needs no table.
func L(_ key: String) -> String {
    LocalizedTables.bundle(for: Language.code)?.localizedString(forKey: key, value: key, table: nil) ?? key
}

enum LocalizedTables {
    private static var cache: [String: Bundle] = [:]
    private static let lock = NSLock()

    static func bundle(for code: String) -> Bundle? {
        lock.lock()
        defer { lock.unlock() }
        if let b = cache[code] { return b }
        guard let path = Bundle.main.path(forResource: code, ofType: "lproj"), let b = Bundle(path: path) else {
            return nil
        }
        cache[code] = b
        return b
    }
}
