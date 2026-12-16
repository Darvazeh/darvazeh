import AppKit
import Foundation

/// Runs darvazehd (bundled in Contents/MacOS) as a LaunchAgent for this user and
/// does the one-time system setup. darvazehd keeps running when the app quits, so
/// browsers keep their PAC and fall back to a direct connection when disconnected.
enum Service {
    static let label = "io.github.darvazeh.darvazehd"

    static var dataDir: URL {
        FileManager.default.homeDirectoryForCurrentUser
            .appendingPathComponent("Library/Application Support/Darvazeh", isDirectory: true)
    }

    static var logFile: URL { dataDir.appendingPathComponent("darvazeh.log") }

    static var binary: URL? {
        Bundle.main.url(forAuxiliaryExecutable: "darvazehd")
    }

    static var plistURL: URL {
        FileManager.default.homeDirectoryForCurrentUser
            .appendingPathComponent("Library/LaunchAgents/\(label).plist")
    }

    /// The port in settings.json, else 8899. -port is not passed, so the service reads the same file.
    static var port: Int {
        let url = dataDir.appendingPathComponent("settings.json")
        if let data = try? Data(contentsOf: url),
           let obj = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
           let p = obj["port"] as? Int, (1...65535).contains(p) {
            return p
        }
        return 8899
    }

    private static var domain: String { "gui/\(getuid())" }

    // MARK: - commands

    @discardableResult
    static func run(_ path: String, _ args: [String]) -> (status: Int32, output: String) {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: path)
        p.arguments = args
        let pipe = Pipe()
        p.standardOutput = pipe
        p.standardError = pipe
        do { try p.run() } catch { return (-1, error.localizedDescription) }
        let data = pipe.fileHandleForReading.readDataToEndOfFile()
        p.waitUntilExit()
        return (p.terminationStatus, String(decoding: data, as: UTF8.self))
    }

    static func darvazehd(_ args: [String]) -> (status: Int32, output: String) {
        guard let bin = binary else { return (-1, "darvazehd is missing from the app bundle") }
        return run(bin.path, ["-data", dataDir.path] + args)
    }

    // MARK: - LaunchAgent

    static func agentPlist(binary: URL) -> [String: Any] {
        [
            "Label": label,
            "ProgramArguments": [binary.path, "-data", dataDir.path],
            "RunAtLoad": true,
            "KeepAlive": true,
            "ProcessType": "Interactive",
            "StandardErrorPath": dataDir.appendingPathComponent("darvazehd.err.log").path,
        ]
    }

    static var isLoaded: Bool { run("/bin/launchctl", ["print", "\(domain)/\(label)"]).status == 0 }

    /// Writes the LaunchAgent (again if the app moved) and starts it.
    static func ensureRunning() {
        guard let bin = binary else { return }
        try? FileManager.default.createDirectory(at: dataDir, withIntermediateDirectories: true)
        try? FileManager.default.createDirectory(at: plistURL.deletingLastPathComponent(),
                                                 withIntermediateDirectories: true)
        let want = try? PropertyListSerialization.data(fromPropertyList: agentPlist(binary: bin),
                                                       format: .xml, options: 0)
        let have = try? Data(contentsOf: plistURL)
        let changed = want != have
        if changed, let want {
            try? want.write(to: plistURL, options: .atomic)
        }
        if changed && isLoaded {
            run("/bin/launchctl", ["bootout", "\(domain)/\(label)"])
        }
        if changed || !isLoaded {
            run("/bin/launchctl", ["bootstrap", domain, plistURL.path])
        }
        run("/bin/launchctl", ["kickstart", "\(domain)/\(label)"])
    }

    static func restart() {
        if isLoaded {
            run("/bin/launchctl", ["kickstart", "-k", "\(domain)/\(label)"])
        } else {
            ensureRunning()
        }
    }

    static func stop() {
        run("/bin/launchctl", ["bootout", "\(domain)/\(label)"])
    }

    static func removeAgent() {
        stop()
        try? FileManager.default.removeItem(at: plistURL)
    }

    // MARK: - system proxy setting

    /// darvazehd keeps a backup of the previous settings while the PAC is installed.
    static var pacInstalled: Bool {
        FileManager.default.fileExists(atPath: dataDir.appendingPathComponent("sysproxy_backup.json").path)
    }

    /// Runs `darvazehd pac install|uninstall` as administrator (macOS asks for the password).
    /// Returns nil on success, else the error message (nil error text when the user cancelled).
    static func pac(_ action: String, prompt: String) -> (ok: Bool, message: String?) {
        guard let bin = binary else { return (false, "darvazehd is missing from the app bundle") }
        let cmd = [bin.path, "-data", dataDir.path, "-port", String(port), "pac", action]
            .map(shellQuote).joined(separator: " ")
        let source = "do shell script \(appleScriptString(cmd)) with prompt \(appleScriptString(prompt)) with administrator privileges"
        var err: NSDictionary?
        guard let script = NSAppleScript(source: source) else { return (false, "AppleScript error") }
        script.executeAndReturnError(&err)
        if let err {
            if (err[NSAppleScript.errorNumber] as? Int) == -128 { return (false, nil) } // cancelled
            return (false, err[NSAppleScript.errorMessage] as? String ?? "\(err)")
        }
        return (true, nil)
    }

    static func shellQuote(_ s: String) -> String {
        "'" + s.replacingOccurrences(of: "'", with: "'\\''") + "'"
    }

    static func appleScriptString(_ s: String) -> String {
        "\"" + s.replacingOccurrences(of: "\\", with: "\\\\").replacingOccurrences(of: "\"", with: "\\\"") + "\""
    }
}
