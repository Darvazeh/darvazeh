import AppKit
import ServiceManagement
import SwiftUI

struct SettingsView: View {
    var body: some View {
        TabView {
            GeneralTab().tabItem { Label(L("General"), systemImage: "gearshape") }
            ServersTab().tabItem { Label(L("Servers"), systemImage: "server.rack") }
            AdvancedTab().tabItem { Label(L("Advanced"), systemImage: "wrench.and.screwdriver") }
            AboutTab().tabItem { Label(L("About"), systemImage: "info.circle") }
        }
        .frame(width: 520, height: 440)
    }
}

struct GeneralTab: View {
    @EnvironmentObject private var model: AppModel
    @AppStorage(Language.key) private var language = Language.persian.rawValue

    var body: some View {
        Form {
            Section {
                Picker(L("Route through Iran"), selection: Binding(get: { model.status?.mode ?? "iran" },
                                                                    set: { model.setMode($0) })) {
                    Text(L("Only Iranian sites (recommended)")).tag("iran")
                    Text(L("All traffic")).tag("all")
                }
                .pickerStyle(.radioGroup)
                Toggle(L("Connect automatically when the service starts"),
                       isOn: Binding(get: { model.status?.autoConnect ?? false }, set: { model.setAutoConnect($0) }))
            }
            .disabled(model.offline)
            Section {
                Toggle(L("Open Darvazeh at login"),
                       isOn: Binding(get: { model.openAtLogin }, set: { model.openAtLogin = $0 }))
                if model.loginItemStatus == .requiresApproval {
                    HStack {
                        Text(L("Allow Darvazeh in System Settings › General › Login Items."))
                            .font(.caption).foregroundStyle(.secondary)
                        Button(L("Open…")) { SMAppService.openSystemSettingsLoginItems() }
                    }
                }
                Toggle(L("Notifications"), isOn: $model.notificationsOn)
                Toggle(L("Show speed next to the menu bar icon"), isOn: $model.showSpeed)
            }
            Section {
                Picker(L("Language"), selection: $language) {
                    ForEach(Language.allCases) { Text($0.title).tag($0.rawValue) }
                }
            }
        }
        .formStyle(.grouped)
    }
}

struct ServersTab: View {
    @EnvironmentObject private var model: AppModel
    @State private var newServer = ""
    @State private var adding = false

    var body: some View {
        let servers = model.status?.servers ?? []
        let current = model.isConnected ? model.status?.current : nil
        Form {
            Section {
                if servers.isEmpty {
                    Text(L("No servers yet. Connect or update the list."))
                        .foregroundStyle(.secondary)
                }
                ForEach(servers.prefix(100)) { s in
                    HStack {
                        Image(systemName: s.url == current ? "checkmark.circle.fill" : "circle")
                            .foregroundStyle(s.url == current ? Color.green : Color.secondary)
                            .accessibilityHidden(true)
                        VStack(alignment: .leading) {
                            Text(Format.city(s.city))
                            Text(Format.ltr(s.url) + (s.isp.map { " · " + $0 } ?? ""))
                                .font(.caption).foregroundStyle(.secondary).lineLimit(1)
                        }
                        Spacer()
                        Text(Format.latency(s.latency)).monospacedDigit().foregroundStyle(.secondary)
                        Button(L("Use")) { model.use(s) }
                            .disabled(!model.isConnected || s.url == current)
                    }
                    .accessibilityElement(children: .combine)
                }
            } header: {
                HStack {
                    Text(String(format: L("%d working Iranian servers"), servers.count))
                    Spacer()
                    Text(Format.listAge(hours: model.status?.poolAgeHours ?? 1e9)).foregroundStyle(.secondary)
                }
            } footer: {
                HStack {
                    if model.status?.updating == true, let p = model.status?.progress {
                        ProgressView(value: p.fraction) { Text(Format.progress(p.message)).font(.caption) }
                    }
                    Spacer()
                    Button(L("Update the list now")) { model.updateList() }
                        .disabled(model.status?.updating == true || model.offline)
                }
            }
            Section(L("Your own server")) {
                HStack {
                    TextField(L("Server address"), text: $newServer, prompt: Text(verbatim: "socks5://1.2.3.4:1080"))
                        .environment(\.layoutDirection, .leftToRight)
                        .onSubmit(add)
                    Button(L("Add"), action: add).disabled(newServer.isEmpty || adding || model.offline)
                }
                if let err = model.addError {
                    Text(err).font(.caption).foregroundStyle(.red)
                } else {
                    Text(L("For example a server you run in Iran. It is tested on the next list update."))
                        .font(.caption).foregroundStyle(.secondary)
                }
            }
        }
        .formStyle(.grouped)
    }

    private func add() {
        adding = true
        Task {
            if await model.add(newServer) { newServer = "" } // keep the text on error
            adding = false
        }
    }
}

struct AdvancedTab: View {
    @EnvironmentObject private var model: AppModel
    @State private var working = false
    @State private var confirmUninstall = false

    var body: some View {
        Form {
            Section(L("System proxy setting")) {
                LabeledContent(L("Browsers use Darvazeh"),
                               value: model.pacInstalled ? L("Yes") : L("Not set up"))
                LabeledContent(L("Local address"), value: Format.ltr("127.0.0.1:\(Service.port)"))
                HStack {
                    Button(model.pacInstalled ? L("Set up again…") : L("Set up…")) {
                        run { await model.installPAC() }
                    }
                    Button(L("Remove from system settings…")) {
                        run { _ = await model.uninstallPAC() }
                    }
                    .disabled(!model.pacInstalled)
                }
                .disabled(working)
                if let err = model.setupError {
                    Text(err).font(.caption).foregroundStyle(.red)
                }
            }
            Section(L("Background service")) {
                Button(L("Show the welcome screen")) { Welcome.show() }
                LabeledContent(L("Status"), value: model.offline ? L("Not running") : L("Running"))
                Button(L("Restart the service")) { model.restartService() }
            }
            Section(L("Log")) {
                ScrollView {
                    Text(model.logs.suffix(80).joined(separator: "\n"))
                        .font(.system(.caption, design: .monospaced))
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .textSelection(.enabled)
                        .environment(\.layoutDirection, .leftToRight)
                }
                .frame(height: 110)
                HStack {
                    Button(L("Copy the log")) {
                        NSPasteboard.general.clearContents()
                        NSPasteboard.general.setString(model.logs.joined(separator: "\n"), forType: .string)
                    }
                    Button(L("Open the log folder")) {
                        NSWorkspace.shared.activateFileViewerSelecting([Service.logFile])
                    }
                }
            }
            Section {
                Button(L("Uninstall Darvazeh…"), role: .destructive) { confirmUninstall = true }
            } footer: {
                Text(L("Puts your proxy settings back, removes the background service and moves the app to the Trash."))
                    .font(.caption).foregroundStyle(.secondary)
            }
        }
        .formStyle(.grouped)
        .confirmationDialog(L("Uninstall Darvazeh?"), isPresented: $confirmUninstall) {
            Button(L("Uninstall"), role: .destructive) { run { await model.uninstall() } }
        } message: {
            Text(L("Puts your proxy settings back, removes the background service and moves the app to the Trash."))
        }
    }

    private func run(_ work: @escaping () async -> Void) {
        working = true
        Task { await work(); working = false }
    }
}

struct AboutTab: View {
    private var version: String {
        Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "?"
    }

    var body: some View {
        VStack(spacing: 10) {
            Image(nsImage: NSApp.applicationIconImage)
                .resizable().frame(width: 96, height: 96)
                .accessibilityHidden(true)
            Text(L("Darvazeh")).font(.title.weight(.semibold))
            Text(String(format: L("Version %@"), Format.ltr(version))).foregroundStyle(.secondary)
            Text(L("Iranian sites from anywhere in the world."))
            HStack(spacing: 16) {
                Link(L("Website"), destination: URL(string: "https://github.com/darvazeh/darvazeh")!)
                Link(L("Licence"), destination: URL(string: "https://github.com/darvazeh/darvazeh/blob/main/LICENSE")!)
                Link(L("Privacy"), destination: URL(string: "https://github.com/darvazeh/darvazeh/blob/main/PRIVACY.md")!)
                Link(L("Report a problem"), destination: URL(string: "https://github.com/darvazeh/darvazeh/issues/new/choose")!)
            }
            Text(L("Free proxies are not private. Do not use them for banking or passwords."))
                .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
                .padding(.top, 8)
        }
        .padding(24)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

struct WelcomeView: View {
    @EnvironmentObject private var model: AppModel
    var close: () -> Void
    @State private var working = false

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 14) {
                Image(nsImage: NSApp.applicationIconImage).resizable().frame(width: 64, height: 64)
                    .accessibilityHidden(true)
                VStack(alignment: .leading) {
                    Text(L("Welcome to Darvazeh")).font(.title2.weight(.semibold))
                    Text(L("Iranian sites from anywhere in the world.")).foregroundStyle(.secondary)
                }
            }
            point("globe", L("Darvazeh gives your browser an Iranian IP, only for Iranian sites. Everything else stays direct and fast."))
            point("menubar.rectangle", L("It lives in the menu bar. Click the shield to connect or disconnect."))
            point("lock.trianglebadge.exclamationmark", L("Free proxies are not private. Do not use them for banking or passwords."))
            point("key", L("Next, macOS asks for your password once, so Darvazeh can set the proxy setting for your browsers. You can undo it in Settings."))
            if let err = model.setupError {
                Text(err).font(.caption).foregroundStyle(.red)
            }
            HStack {
                Button(L("Later")) { finish() }
                Spacer()
                Button(model.pacInstalled ? L("Done") : L("Continue")) {
                    if model.pacInstalled { finish(); return }
                    working = true
                    Task {
                        await model.installPAC()
                        working = false
                        if model.pacInstalled { finish() }
                    }
                }
                .keyboardShortcut(.defaultAction)
                .disabled(working)
            }
        }
        .padding(24)
        .frame(width: 460)
    }

    private func point(_ symbol: String, _ text: String) -> some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: symbol).frame(width: 22).foregroundStyle(.tint).accessibilityHidden(true)
            Text(text).fixedSize(horizontal: false, vertical: true)
        }
    }

    private func finish() {
        if !model.didOnboard {
            model.didOnboard = true
            if model.loginItemStatus != .enabled { model.openAtLogin = true } // on by default
        }
        close()
    }
}
