import AppKit
import SwiftUI

@main
struct DarvazehApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var delegate
    @ObservedObject private var model = AppModel.shared
    @AppStorage(Language.key) private var language = Language.persian.rawValue

    var body: some Scene {
        MenuBarExtra {
            MenuPanel()
                .environmentObject(model)
                .appLanguage(language)
        } label: {
            MenuBarLabel()
                .environmentObject(model)
        }
        .menuBarExtraStyle(.window)

        Settings {
            SettingsView()
                .environmentObject(model)
                .appLanguage(language)
        }
    }
}

@MainActor
final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        if !AppModel.shared.didOnboard {
            Welcome.show()
        }
    }
}

/// The first-run window, shown once at the first launch (and from Settings › Advanced).
@MainActor
enum Welcome {
    private static var window: NSWindow?

    static func show() {
        if window == nil {
            let view = WelcomeView(close: { Welcome.close() })
                .environmentObject(AppModel.shared)
                .appLanguage(Language.code)
            let w = NSWindow(contentViewController: NSHostingController(rootView: view))
            w.title = L("Welcome to Darvazeh")
            w.styleMask = [.titled, .closable]
            w.isReleasedWhenClosed = false
            w.center()
            window = w
        }
        NSApp.activate(ignoringOtherApps: true)
        window?.makeKeyAndOrderFront(nil)
    }

    static func close() {
        window?.close()
        window = nil
    }
}

/// The app's language. Persian by default (docs/design.md); Settings › General changes it at once.
enum Language: String, CaseIterable, Identifiable {
    case persian = "fa", english = "en", system = "system"
    var id: String { rawValue }

    var title: String {
        switch self {
        case .persian: return "فارسی"
        case .english: return "English"
        case .system: return L("Same as macOS")
        }
    }

    static let key = "language"

    /// "fa" or "en".
    static var code: String {
        let v = UserDefaults.standard.string(forKey: key) ?? Language.persian.rawValue
        if v != Language.system.rawValue { return v }
        let pref = Bundle.preferredLocalizations(from: ["fa", "en"], forPreferences: Locale.preferredLanguages)
        return pref.first ?? "en"
    }

    static var isPersian: Bool { code == "fa" }
}

extension View {
    /// Locale and layout direction for the chosen language.
    func appLanguage(_ value: String) -> some View {
        _ = value
        let fa = Language.isPersian
        return self
            .environment(\.locale, Locale(identifier: fa ? "fa_IR" : "en_US"))
            .environment(\.layoutDirection, fa ? .rightToLeft : .leftToRight)
    }
}

/// The menu bar icon: a template SF Symbol that macOS tints, plus optional speed.
struct MenuBarLabel: View {
    @EnvironmentObject private var model: AppModel
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        HStack(spacing: 4) {
            icon
            if model.showSpeed, model.isConnected {
                Text(Format.speed(model.downSpeed))
                    .monospacedDigit()
            }
        }
        .accessibilityLabel(Text(StateCopy.title(model)))
    }

    @ViewBuilder private var icon: some View {
        let image = Image(systemName: StateCopy.symbol(model))
        if #available(macOS 14.0, *), model.isBusy, !reduceMotion {
            image.symbolEffect(.pulse, options: .repeating)
        } else {
            image
        }
    }
}

/// Words and symbols for each state (docs/design.md, "States and copy").
enum StateCopy {
    @MainActor static func title(_ m: AppModel) -> String {
        switch m.state {
        case nil: return L("Service not available")
        case .disconnected: return L("Not connected")
        case .connecting: return L("Connecting…")
        case .connected: return L("Connected · Iranian IP")
        }
    }

    @MainActor static func line(_ m: AppModel) -> String {
        switch m.state {
        case nil: return L("Restarting the background service…")
        case .disconnected: return L("Press the button to connect.")
        case .connecting:
            let msg = m.status?.progress?.message ?? ""
            return msg.isEmpty ? L("Finding the best server…") : Format.progress(msg)
        case .connected:
            return m.status?.mode == "all"
                ? L("All traffic goes through Iran.")
                : L("Iranian sites open through Iran, the rest directly.")
        }
    }

    @MainActor static func symbol(_ m: AppModel) -> String {
        switch m.state {
        case nil: return "shield.slash"
        case .disconnected: return "shield"
        case .connecting: return "shield.lefthalf.filled"
        case .connected: return "checkmark.shield.fill"
        }
    }
}
