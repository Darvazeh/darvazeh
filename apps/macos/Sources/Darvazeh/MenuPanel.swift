import AppKit
import SwiftUI

/// The panel under the menu bar icon (docs/design.md, "macOS: a menu bar app").
struct MenuPanel: View {
    @EnvironmentObject private var model: AppModel

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            header
            if !model.pacInstalled && !model.offline {
                SetupBanner()
            }
            if model.isBusy, let p = model.status?.progress {
                ProgressView(value: p.fraction)
                    .progressViewStyle(.linear)
                    .accessibilityLabel(Text(L("Connecting…")))
            }
            modePicker
            if model.isConnected {
                ConnectionDetails()
            }
            if let browser = model.status?.staleBrowsers.first {
                StaleBrowserBanner(name: browser)
            }
            ServerMenu()
            Text(L("Free proxies are not private. Do not use them for banking or passwords."))
                .font(.caption)
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
            Divider()
            footer
        }
        .padding(16)
        .frame(width: 320)
    }

    private var header: some View {
        HStack(alignment: .center, spacing: 12) {
            VStack(alignment: .leading, spacing: 3) {
                Text(StateCopy.title(model))
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(titleColor)
                Text(StateCopy.line(model))
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            Spacer(minLength: 8)
            Toggle(isOn: Binding(get: { model.state == .connected || model.state == .connecting },
                                 set: { _ in model.toggle() })) {
                Text(L("Connect"))
            }
            .toggleStyle(.switch)
            .controlSize(.large)
            .labelsHidden()
            .tint(.green)
            .disabled(model.offline)
            .keyboardShortcut(.return, modifiers: .command)
            .accessibilityLabel(Text(model.isConnected ? L("Disconnect") : L("Connect")))
        }
    }

    private var titleColor: Color {
        switch model.state {
        case .connected: return .green
        case .connecting: return .orange
        default: return .primary
        }
    }

    private var modePicker: some View {
        Picker(L("Mode"), selection: Binding(get: { model.status?.mode ?? "iran" }, set: { model.setMode($0) })) {
            Text(L("Only Iranian sites")).tag("iran")
            Text(L("All traffic")).tag("all")
        }
        .pickerStyle(.segmented)
        .labelsHidden()
        .disabled(model.offline)
        .help(model.status?.mode == "all"
              ? L("Everything goes through Iran. Foreign sites may be slower.")
              : L("Only Iranian sites go through Iran; the rest stays direct and fast. (Recommended)"))
    }

    private var footer: some View {
        HStack {
            SettingsButton()
            Spacer()
            Button(L("Quit Darvazeh")) { confirmQuit() }
                .keyboardShortcut("q")
        }
        .buttonStyle(.borderless)
    }

    private func confirmQuit() {
        let alert = NSAlert()
        alert.messageText = L("Quit Darvazeh?")
        alert.informativeText = L("The background service keeps Iranian sites working while the menu bar icon is closed. Stop it too?")
        alert.addButton(withTitle: L("Quit and keep the service"))
        alert.addButton(withTitle: L("Quit and stop the service"))
        alert.addButton(withTitle: L("Cancel"))
        NSApp.activate(ignoringOtherApps: true)
        switch alert.runModal() {
        case .alertFirstButtonReturn: model.quit(stopService: false)
        case .alertSecondButtonReturn: model.quit(stopService: true)
        default: break
        }
    }
}

/// Opens the Settings window (⌘,).
struct SettingsButton: View {
    var body: some View {
        if #available(macOS 14.0, *) {
            SettingsLink { Text(L("Settings…")) }
                .keyboardShortcut(",")
        } else {
            Button(L("Settings…")) {
                NSApp.activate(ignoringOtherApps: true)
                NSApp.sendAction(Selector(("showSettingsWindow:")), to: nil, from: nil)
            }
            .keyboardShortcut(",")
        }
    }
}

struct ConnectionDetails: View {
    @EnvironmentObject private var model: AppModel

    var body: some View {
        let s = model.status
        let exit = s?.exit
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Label(Format.city(exit?.city), systemImage: "mappin.and.ellipse")
                    .font(.headline)
                Spacer()
                Text(Format.latency(exit?.latency))
                    .monospacedDigit()
                    .foregroundStyle(.secondary)
                    .accessibilityLabel(Text(L("Latency")) + Text(" ") + Text(Format.latency(exit?.latency)))
            }
            Grid(alignment: .leading, horizontalSpacing: 10, verticalSpacing: 4) {
                GridRow {
                    Text(L("IP")).foregroundStyle(.secondary)
                    HStack(spacing: 4) {
                        Text(Format.ltr(exit?.exitIP ?? "?")).monospaced().textSelection(.enabled)
                        Button {
                            NSPasteboard.general.clearContents()
                            NSPasteboard.general.setString(exit?.exitIP ?? "", forType: .string)
                        } label: {
                            Image(systemName: "doc.on.doc")
                        }
                        .buttonStyle(.borderless)
                        .help(L("Copy IP"))
                        .accessibilityLabel(Text(L("Copy IP")))
                    }
                }
                GridRow {
                    Text(L("Operator")).foregroundStyle(.secondary)
                    Text(exit?.isp?.isEmpty == false ? exit!.isp! : "—").lineLimit(1)
                }
            }
            .font(.callout)
            TimelineView(.periodic(from: .now, by: 1)) { ctx in
                HStack(spacing: 14) {
                    Label(Format.bytes(s?.bytesDown ?? 0), systemImage: "arrow.down")
                    Label(Format.bytes(s?.bytesUp ?? 0), systemImage: "arrow.up")
                    Spacer()
                    Label(Format.duration(since: s?.since ?? 0, now: ctx.date), systemImage: "clock")
                }
                .font(.caption)
                .monospacedDigit()
                .foregroundStyle(.secondary)
            }
        }
        .padding(10)
        .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 10))
    }
}

struct ServerMenu: View {
    @EnvironmentObject private var model: AppModel

    var body: some View {
        let servers = model.status?.servers ?? []
        let current = model.isConnected ? model.status?.current : nil
        HStack {
            Menu {
                if servers.isEmpty {
                    Text(L("No servers yet. Connect or update the list."))
                }
                ForEach(servers.prefix(30)) { server in
                    Button {
                        model.use(server)
                    } label: {
                        if server.url == current {
                            Label(serverTitle(server), systemImage: "checkmark")
                        } else {
                            Text(serverTitle(server))
                        }
                    }
                    .disabled(!model.isConnected)
                }
                Divider()
                Button(L("Update the list now")) { model.updateList() }
                    .disabled(model.status?.updating == true)
                SettingsButton()
            } label: {
                Label(menuTitle(servers.count, current: servers.first { $0.url == current }), systemImage: "server.rack")
            }
            .menuStyle(.borderlessButton)
            .fixedSize()
            Spacer()
            if model.status?.updating == true {
                ProgressView().controlSize(.small)
            }
        }
        .disabled(model.offline)
    }

    private func serverTitle(_ s: Status.Server) -> String {
        "\(Format.city(s.city)) · \(Format.latency(s.latency))"
    }

    private func menuTitle(_ count: Int, current: Status.Server?) -> String {
        if let current { return serverTitle(current) }
        return String(format: L("%d working Iranian servers"), count)
    }
}

struct SetupBanner: View {
    @EnvironmentObject private var model: AppModel
    @State private var working = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Label(L("Browsers are not set up yet"), systemImage: "exclamationmark.triangle.fill")
                .font(.callout.weight(.semibold))
                .foregroundStyle(.orange)
            Text(L("Darvazeh needs to set your Mac's proxy setting once. macOS will ask for your password."))
                .font(.caption)
                .fixedSize(horizontal: false, vertical: true)
            if let err = model.setupError {
                Text(err).font(.caption).foregroundStyle(.red)
            }
            Button(L("Set up…")) {
                working = true
                Task { await model.installPAC(); working = false }
            }
            .disabled(working)
        }
        .padding(10)
        .background(.orange.opacity(0.12), in: RoundedRectangle(cornerRadius: 10))
    }
}

struct StaleBrowserBanner: View {
    @EnvironmentObject private var model: AppModel
    var name: String

    var body: some View {
        HStack(alignment: .top) {
            Text(String(format: L("%@ was already open. Restart it once so it uses Darvazeh (tabs come back)."),
                        Format.ltr(name)))
                .font(.caption)
                .fixedSize(horizontal: false, vertical: true)
            Spacer()
            Button(String(format: L("Restart %@"), Format.ltr(name))) { model.restartBrowser(name) }
                .controlSize(.small)
        }
        .padding(10)
        .background(.blue.opacity(0.10), in: RoundedRectangle(cornerRadius: 10))
    }
}
