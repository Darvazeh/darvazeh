import AppKit
import SwiftUI

/// The panel under the menu bar icon (docs/design.md: "macOS: a menu bar app" and "Brand: Firouzeh").
/// Minimal: a big state word, one line under it, the gate switch, then the details.
struct MenuPanel: View {
    @EnvironmentObject private var model: AppModel
    @Environment(\.colorScheme) private var scheme
    @Environment(\.colorSchemeContrast) private var contrast

    var body: some View {
        VStack(spacing: 14) {
            HStack {
                Wordmark()
                Spacer()
                if model.status?.updating == true {
                    ProgressView().controlSize(.small)
                        .help(L("Updating the server list…"))
                }
            }
            if !model.pacInstalled && !model.offline {
                SetupBanner()
            }
            if let browser = model.status?.staleBrowsers.first {
                StaleBrowserBanner(name: browser)
            }
            VStack(spacing: 4) {
                Text(StateCopy.title(model))
                    .font(.system(size: model.state == nil ? 22 : 40, weight: .heavy))
                    .foregroundStyle(titleColor)
                    .contentTransition(.opacity)
                Text(StateCopy.line(model))
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .multilineTextAlignment(.center)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .accessibilityElement(children: .combine)
            Toggle(isOn: Binding(get: { model.state == .connected || model.state == .connecting },
                                 set: { _ in model.toggle() })) {
                Text(L("Connect"))
            }
            .toggleStyle(GateSwitchStyle(connecting: model.isBusy))
            .disabled(model.offline)
            .keyboardShortcut(.return, modifiers: .command)
            .accessibilityLabel(Text(model.state == .disconnected ? L("Connect") : L("Disconnect")))
            if model.isBusy, let p = model.status?.progress, let f = p.fraction {
                ProgressView(value: f)
                    .tint(Brand.goldText(scheme))
                    .accessibilityLabel(Text(L("Connecting…")))
            }
            modePicker
            if model.isConnected {
                ConnectionDetails()
            }
            ServerMenu()
            Text(L("Free proxies are not private. Do not use them for banking or passwords."))
                .font(.caption)
                .foregroundStyle(.secondary)
                .multilineTextAlignment(.center)
                .fixedSize(horizontal: false, vertical: true)
            Divider()
            footer
        }
        .padding(16)
        .frame(width: 320)
    }

    private var titleColor: Color {
        if contrast == .increased { return .primary }
        switch model.state {
        case .connected: return Brand.connected(scheme)
        case .connecting: return Brand.goldText(scheme)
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
        .fixedSize()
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
        VStack(spacing: 8) {
            TimelineView(.periodic(from: .now, by: 1)) { ctx in
                HStack(spacing: 8) {
                    Tile(value: Format.latency(exit?.latency), label: L("Ping"))
                    Tile(value: Format.bytes(s?.bytesDown ?? 0), label: L("Download"))
                    Tile(value: Format.duration(since: s?.since ?? 0, now: ctx.date), label: L("Time"))
                }
            }
            HStack(alignment: .center) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(Format.city(exit?.city) + (exit?.isp?.isEmpty == false ? " · " + exit!.isp! : ""))
                        .lineLimit(1)
                    Text(String(format: L("Exit: %@"), Format.ltr(exit?.exitIP ?? "?")))
                        .font(.caption).foregroundStyle(.secondary).textSelection(.enabled)
                }
                Spacer()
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
            .padding(10)
            .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 10))
        }
    }
}

/// A small figure with its label, like the Linux app's tiles.
struct Tile: View {
    var value: String
    var label: String
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        VStack(spacing: 2) {
            Text(value).font(.callout.weight(.semibold)).monospacedDigit().lineLimit(1).minimumScaleFactor(0.7)
            Text(label).font(.caption).foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 8)
        .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 10))
        .overlay(RoundedRectangle(cornerRadius: 10).strokeBorder(Brand.goldText(scheme).opacity(0.22), lineWidth: 1))
        .accessibilityElement(children: .combine)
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
    @Environment(\.colorScheme) private var scheme
    @State private var working = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Label(L("Browsers are not set up yet"), systemImage: "exclamationmark.triangle.fill")
                .font(.callout.weight(.semibold))
                .foregroundStyle(Brand.goldText(scheme))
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
        .background(Brand.gold.opacity(0.14), in: RoundedRectangle(cornerRadius: 10))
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
        .background(Brand.firouzeh.opacity(0.14), in: RoundedRectangle(cornerRadius: 10))
    }
}
