import AppKit
import CoreText
import SwiftUI

/// The Firouzeh brand (docs/design.md, "Brand: Firouzeh"). On macOS the system materials stay;
/// the brand colours are used for the gate switch, the state word and accents. With Increase
/// Contrast on, views fall back to system colours.
enum Brand {
    static let firouzeh = Color(hex: 0x1A9E9A)
    static let lapis = Color(hex: 0x14315F)
    static let gold = Color(hex: 0xE9C46A)
    static let chalk = Color(hex: 0xF4EFE2)

    /// The word وصل and other "on" text.
    static func connected(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color(hex: 0x5FE0D6) : Color(hex: 0x0B6E6A)
    }

    static func goldText(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? gold : Color(hex: 0x8A6418)
    }

    static func knobOff(_ scheme: ColorScheme) -> Color { scheme == .dark ? lapis : .white }

    static func gateOff(_ scheme: ColorScheme) -> (arch: Color, door: Color) {
        scheme == .dark ? (Color(hex: 0x3D5A7A), Color(hex: 0x0E2A3A)) : (Color(hex: 0x9FB1B9), .white)
    }

    /// Registers the bundled Lalezar font (only for the "دروازه" wordmark).
    static func registerFonts() {
        guard let url = Bundle.main.url(forResource: "Lalezar-Regular", withExtension: "ttf", subdirectory: "Fonts")
        else { return }
        CTFontManagerRegisterFontsForURL(url as CFURL, .process, nil)
    }

    static func wordmarkFont(size: CGFloat) -> Font {
        NSFont(name: "Lalezar-Regular", size: size) != nil ? .custom("Lalezar-Regular", size: size) : .system(size: size, weight: .heavy)
    }
}

extension Color {
    init(hex: UInt32) {
        self.init(.sRGB, red: Double((hex >> 16) & 0xFF) / 255, green: Double((hex >> 8) & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: 1)
    }
}

// MARK: - The gate

/// The gate logo: a Persian pointed arch with a doorway, in a 24 × 24 design grid
/// (the same paths as the Linux app).
struct GateArch: Shape {
    func path(in rect: CGRect) -> Path {
        Gate.arch.path(in: rect)
    }
}

struct GateDoor: Shape {
    func path(in rect: CGRect) -> Path {
        Gate.door.path(in: rect)
    }
}

enum Gate {
    struct Grid {
        var build: (inout Path, (CGFloat, CGFloat) -> CGPoint) -> Void

        func path(in rect: CGRect) -> Path {
            let s = min(rect.width, rect.height) / 24
            let ox = rect.midX - 12 * s, oy = rect.midY - 12 * s
            var p = Path()
            build(&p) { CGPoint(x: ox + $0 * s, y: oy + $1 * s) }
            return p
        }
    }

    static let arch = Grid { p, pt in
        p.move(to: pt(4, 22))
        p.addLine(to: pt(4, 13))
        p.addCurve(to: pt(12, 2), control1: pt(4, 8.5), control2: pt(8, 6))
        p.addCurve(to: pt(20, 13), control1: pt(16, 6), control2: pt(20, 8.5))
        p.addLine(to: pt(20, 22))
        p.closeSubpath()
    }

    static let door = Grid { p, pt in
        p.move(to: pt(8.5, 22))
        p.addLine(to: pt(8.5, 14.5))
        p.addCurve(to: pt(12, 9), control1: pt(8.5, 12.3), control2: pt(10.4, 10.7))
        p.addCurve(to: pt(15.5, 14.5), control1: pt(13.6, 10.7), control2: pt(15.5, 12.3))
        p.addLine(to: pt(15.5, 22))
        p.closeSubpath()
    }

    /// The menu bar icon as a template image (macOS tints it): outline when off, half filled while
    /// connecting, filled with an open doorway when connected, crossed out when the service is down.
    static func menuBarImage(_ state: Status.State?) -> NSImage {
        let size = NSSize(width: 18, height: 18)
        let image = NSImage(size: size, flipped: true) { rect in
            guard let ctx = NSGraphicsContext.current?.cgContext else { return false }
            let r = rect.insetBy(dx: 0.75, dy: 0.75)
            let arch = Gate.arch.path(in: r).cgPath
            let door = Gate.door.path(in: r).cgPath
            ctx.setStrokeColor(NSColor.black.cgColor)
            ctx.setFillColor(NSColor.black.cgColor)
            ctx.setLineJoin(.round)
            ctx.setLineWidth(1.4)
            switch state {
            case .connected: // filled, doorway cut out
                ctx.addPath(arch)
                ctx.addPath(door)
                ctx.fillPath(using: .evenOdd)
            case .connecting:
                ctx.addPath(arch)
                ctx.strokePath()
                ctx.addPath(door)
                ctx.fillPath()
            case .disconnected:
                ctx.addPath(arch)
                ctx.strokePath()
                ctx.setLineWidth(1.1)
                ctx.addPath(door)
                ctx.strokePath()
            case nil:
                ctx.setAlpha(0.55)
                ctx.addPath(arch)
                ctx.strokePath()
                ctx.setLineWidth(1.6)
                ctx.move(to: CGPoint(x: 2, y: 2))
                ctx.addLine(to: CGPoint(x: 16, y: 16))
                ctx.strokePath()
            }
            return true
        }
        image.isTemplate = true
        return image
    }
}

/// The gate logo in colour.
struct GateLogo: View {
    var on: Bool
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        let off = Brand.gateOff(scheme)
        ZStack {
            GateArch().fill(on ? Brand.firouzeh : off.arch)
            GateDoor().fill(on ? Brand.gold : off.door)
        }
        .aspectRatio(1, contentMode: .fit)
        .accessibilityHidden(true)
    }
}

/// The wordmark: gate logo and "دروازه" in Lalezar.
struct Wordmark: View {
    var body: some View {
        HStack(spacing: 6) {
            GateLogo(on: true).frame(width: 20, height: 20)
            Text(L("Darvazeh")).font(Brand.wordmarkFont(size: 20))
        }
        .accessibilityElement(children: .combine)
    }
}

// MARK: - The gate switch

/// The big pill switch whose round knob is the gate. Still a real Toggle: keyboard, checked
/// state and an accessible name that says the action.
struct GateSwitchStyle: ToggleStyle {
    var connecting: Bool

    func makeBody(configuration: Configuration) -> some View {
        GateSwitch(isOn: configuration.$isOn, connecting: connecting)
    }
}

struct GateSwitch: View {
    @Binding var isOn: Bool
    var connecting: Bool
    @Environment(\.colorScheme) private var scheme
    @Environment(\.colorSchemeContrast) private var contrast
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(\.isEnabled) private var isEnabled
    @State private var pulse = false

    static let size = CGSize(width: 168, height: 70)

    var body: some View {
        let on = isOn && !connecting
        let high = contrast == .increased
        let track: AnyShapeStyle = on
            ? AnyShapeStyle(high ? Color.accentColor : Brand.firouzeh)
            : AnyShapeStyle(.quaternary)
        let knob = Self.size.height - 10
        Button {
            withAnimation(reduceMotion ? nil : .spring(response: 0.35, dampingFraction: 0.8)) {
                isOn.toggle()
            }
        } label: {
            ZStack(alignment: on || connecting ? .trailing : .leading) {
                Capsule().fill(track)
                Capsule().strokeBorder(Brand.goldText(scheme).opacity(high ? 0.8 : 0.25), lineWidth: 1)
                Circle()
                    .fill(on ? Brand.chalk : Brand.knobOff(scheme))
                    .overlay(GateLogo(on: on || connecting).padding(knob * 0.2))
                    .frame(width: knob, height: knob)
                    .shadow(color: .black.opacity(0.25), radius: 3, y: 1)
                    .padding(5)
            }
            .frame(width: Self.size.width, height: Self.size.height)
            .shadow(color: glow.opacity(glowOpacity(on: on)), radius: 14)
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .opacity(isEnabled ? 1 : 0.45)
        .accessibilityAddTraits(isOn ? .isSelected : [])
        .onAppear { startPulse() }
        .onChange(of: connecting) { _ in startPulse() }
    }

    private var glow: Color { connecting ? Brand.gold : Brand.firouzeh }

    private func glowOpacity(on: Bool) -> Double {
        if connecting { return reduceMotion ? 0.6 : (pulse ? 0.9 : 0.2) }
        return on ? 0.55 : 0
    }

    private func startPulse() {
        guard connecting, !reduceMotion else { pulse = false; return }
        withAnimation(.easeInOut(duration: 0.9).repeatForever(autoreverses: true)) { pulse = true }
    }
}
