# Design guidelines

How every Darvazeh app should look and behave. The apps share one job and one [local API](api.md), so
they share the same states, words and settings. The *shell* around them (menu bar, tray, window) follows
each platform's own conventions, so Darvazeh feels native everywhere instead of looking the same everywhere.

For deeper UI/UX lookups (contrast, focus, motion, stack-specific rules) Claude Code sessions in this repo
have the [UI/UX Pro Max](../.claude/skills/ui-ux-pro-max/SOURCE.md) skill. This file wins where they differ.

## Principles

1. **One action.** The main thing anyone does is connect or disconnect. It is the biggest control and is
   reachable in one click from wherever the app lives (menu bar, tray, window).
2. **The state is always visible.** Off, connecting, connected and "service not running" each look different
   in the icon, the colour *and* the words, never in colour alone.
3. **Honest about safety.** Free public proxies are not private. The warning stays visible, in plain words.
4. **Persian first, right to left.** Persian is the default language. IPs, URLs and browser names are wrapped
   in a left-to-right isolate (`U+2066 … U+2069`) and a sentence never *starts* with a Latin word, or the
   whole line is laid out left to right.
5. **Native shell, branded centre.** Use the platform's own materials, icons, menus and notification
   system; do not draw custom blur or title bars. The one branded control is the gate switch (below):
   it is the app's identity, so it looks the same everywhere.

## States and copy

Every app shows the same five states with the same words. `state` comes from `/api/status`; *offline*
means the API does not answer.

| State | State word | Line under it | Gate switch |
|---|---|---|---|
| offline | سرویس در دسترس نیست | در حال راه‌اندازی دوباره‌ی سرویس پس‌زمینه… | dimmed, disabled |
| disconnected | خاموش | یک لمس تا ایران | off: knob at the start, grey gate, dark track |
| connecting | در حال اتصال… | the `progress` message | gold glow, pulsing (static with Reduce Motion) |
| connected | وصل | با IP ایران، از {city} | on: knob at the end, turquoise and gold gate, turquoise track |

- The state word is one short word, big and bold. Do not write "the gate is open/closed": the gate is
  the logo, not a metaphor in the copy.
- The mode (only Iranian sites / all traffic) is shown by the mode pills under the switch, not in the title.

- Latency is shown in milliseconds (`410 ms`), not seconds.
- Common city names are shown in Persian (`تهران`); unknown cities stay as given.
- Errors say what to do next, next to the control that failed (for example under the "add server" field),
  and keep what the user typed.
- Notifications only for changes the user did not see: *connected* after connecting in the background, and
  an *unexpected* disconnect. Never for a disconnect the user asked for.

## Brand: Firouzeh

Turquoise tile (firouzeh), lapis, gold and chalk, with a faint girih pattern behind the window. The layout
is minimal: a big state word, one line under it, and the big gate switch.

![Linux app in the Firouzeh brand](images/linux-ui-firouzeh.png)

| Token | Dark | Light | Use |
|---|---|---|---|
| `surface` | `#0e2a3a` | `#f6f1e6` | window background (girih pattern at ~6% on top) |
| `text` | `#f4efe2` (chalk) | `#10293a` | primary text |
| `text-muted` | `#a9c3cc` | `#5b6f78` | secondary text (≥ 4.5:1) |
| `accent` | `#1a9e9a` (firouzeh) | `#1a9e9a` | switch track when on, primary buttons (white text) |
| `connected` | `#5fe0d6` | `#0b6e6a` | the word وصل and other "on" text |
| `gold` | `#e9c46a` | `#8a6418` | connecting glow, gate door, hairline borders at 22% |
| `knob-off` | `#14315f` (lapis) | `#ffffff` | switch knob when off |
| `focus` | the accent colour | | 2 px focus ring, always visible |

**The gate switch** is a pill about 184 × 76 px whose round knob *is* the gate logo (a pointed arch with
a gold door). Off: knob at the start (right in RTL), grey gate. On: knob slides to the end, gate turns
turquoise and gold, the track fills with turquoise and glows softly. Connecting: gold glow pulses. It is a
real toggle (keyboard, checked state, an accessible name that says the action), never a picture.

The logo appears in two places only: the knob and next to the "دروازه" wordmark in the title bar.

All text is at least 4.5:1 against its background (WCAG AA) and at least 12 px. With high contrast on,
drop the brand colours and pattern and use the system's. On macOS and Windows keep the system materials
(vibrancy, Mica) and use the brand only for the switch, the state word and accents.

Type: **Vazirmatn** for everything, falling back to Noto Sans Arabic / the system font. **Lalezar** only for
the "دروازه" wordmark.

## Settings

The same settings in every app, grouped the same way. *API* means the service stores it; *app* means
the UI stores it.

| Group | Setting | Default | Where |
|---|---|---|---|
| General | Mode: only Iranian sites / all traffic | only Iranian sites | API `mode` |
| General | Connect automatically when the service starts | off | API `auto_connect` |
| General | Open Darvazeh at login | on | app (LaunchAgent / Startup task / autostart) |
| General | Notifications | on | app |
| Menu bar / tray | Show speed next to the icon | off | app (macOS, Windows) |
| Servers | Server list, pick one while connected | | API `servers`, `/api/use` |
| Servers | Add your own server | | API `/api/add` |
| Servers | Refresh the list now | | API `/api/update` |
| Advanced | Open the log folder / copy the log | | app |
| About | Version, website, licence, privacy | | app |

## macOS: a menu bar app

macOS users expect a small utility like this to live in the menu bar, not the Dock.

- **Shape.** SwiftUI `MenuBarExtra` with `.menuBarExtraStyle(.window)` and `LSUIElement = YES`
  (no Dock icon, no app menu). Left click opens the panel; the panel closes on click outside.
- **Menu bar icon.** A template image (black + alpha, about 18 pt, `isTemplate = true`) so macOS tints it
  for light, dark and tinted menu bars. Three variants: outline (off), filled (on), half-filled with a
  slow animation (connecting; static when Reduce Motion is on). Optional `↓ 1.2 MB/s` text next to it
  (setting "Show speed next to the icon"), in monospaced digits so it does not jitter.
- **Panel (about 320 pt wide).**
  1. Header: status title and line from the table above, and a large `Toggle` (`.toggleStyle(.switch)`)
     or round power button.
  2. Mode: `Picker` with `.pickerStyle(.segmented)`.
  3. When connected: city, exit IP (with a copy button), latency, ↓/↑ and time connected.
  4. Server: a `Menu` listing servers by latency, current one checked, plus "Add server…".
  5. Footer: "Settings…" (`⌘,`, via `SettingsLink`) and "Quit Darvazeh" (`⌘Q`). Quitting asks whether to
     also stop the service, because the service is what keeps sites working.
- **Materials.** Use the system background of `MenuBarExtra` and `.regularMaterial`; do not paint a custom
  navy background. On macOS 26 the panel then gets Liquid Glass automatically. Use SF Symbols, system
  colours, and the brand green only for the connected state.
- **Settings window.** A `Settings` scene with tabs General, Servers, Advanced, About, built with `Form`
  and `.formStyle(.grouped)`.
- **Login item.** `SMAppService.mainApp.register()`; show its state in Settings and link to
  System Settings › General › Login Items if the user turned it off there.
- **Notifications.** `UNUserNotificationCenter`, asked for only after the first successful connection.
- **Accessibility.** `accessibilityLabel` on the toggle and icon-only buttons, full keyboard use in the
  panel, respect Reduce Motion, Increase Contrast and Reduce Transparency.
- **Language.** String Catalog with `fa` (default) and `en`; SwiftUI mirrors the layout for Persian.
- **First run.** One screen: what Darvazeh does, the safety note, and the admin password prompt for the
  proxy setting explained *before* macOS shows it.

## Windows: a tray app

![Windows flyout in the Firouzeh brand](images/windows-flyout.png)


- **Shape.** WinUI 3 (Windows App SDK) app that lives in the notification area. Left click opens a
  small flyout above the tray icon; right click opens a context menu: Connect / Disconnect, mode,
  Open Darvazeh, Settings, Quit. Closing any window keeps the tray icon.
- **Tray icon.** `.ico` with 16, 20, 24 and 32 px frames for every DPI, in light and dark variants that
  follow the taskbar theme, plus a high-contrast variant. Off, on and connecting differ in shape, not only
  colour. The tooltip says the state in words ("دروازه: متصل · تهران").
- **First run.** Windows hides new tray icons in the overflow. Show a one-time tip that explains how to
  pin the icon to the taskbar.
- **Materials.** Acrylic for the flyout (short-lived surface) and Mica for the Settings window (long-lived),
  with the title bar extended into the content. Use `ThemeResource` brushes, Segoe Fluent Icons and the
  system accent; only state colours are brand colours.
- **Settings window.** `NavigationView` with General, Servers, Advanced, About, built from standard
  `ToggleSwitch`, `RadioButtons` and `ListView` controls.
- **Start at login.** `StartupTask` in an MSIX package, or the `HKCU\…\Run` key for the unpackaged build;
  no administrator rights.
- **Notifications.** `AppNotificationManager` toasts.
- **Accessibility.** `AutomationProperties.Name` on icon-only buttons, full keyboard and Narrator
  support, high contrast themes.
- **Language.** `.resw` resources with `fa-IR` (default) and `en-US`; `FlowDirection="RightToLeft"` for Persian.

## Linux

GTK 4 window (`apps/linux/src/darvazeh/gui.py`), with libadwaita when it is installed:

- **One compact window that never scrolls** (380 × 660, fits a 768 px screen and the Steam Deck):
  state word, gate switch, mode pills, three tiles (ping, download, time; upload in the tooltip) and one
  boxed list with where traffic leaves Iran (city, ISP, exit IP with a copy button) and a row that opens
  the servers.
- **Preferences window** (`Ctrl+,`) with three pages in the header's view switcher: General (connect
  automatically, notifications), Servers (list, pick one while connected, refresh, add your own) and Log
  (copy, open folder). Long lists scroll there, never in the main window.
- **libadwaita present**: follows the system light/dark style (Firouzeh dark or light) and high contrast;
  `AdwBanner` for the browser restart, toasts for short confirmations, `AdwAboutDialog`.
  **Without it** (SteamOS, older desktops): the same widgets with a dark stylesheet that defines the
  same named colours, a revealer banner and revealer toasts.
- Shortcuts: `Ctrl+Enter` connect/disconnect, `Ctrl+,` preferences, `F5` refresh the list, `Ctrl+?`
  shortcuts window, `Ctrl+W` close (the service keeps running).
- Next: a StatusNotifierItem tray icon on desktops that have one (KDE). GNOME has no tray, so
  notifications carry the state changes there.

## Checklist before a UI change is merged

- [ ] Every state in the table above is reachable and looks different without colour.
- [ ] Text contrast at least 4.5:1, text at least 12 px, focus ring visible on every control.
- [ ] Icon-only controls have an accessible name.
- [ ] Persian text is right to left; IPs and URLs read left to right.
- [ ] Works with the keyboard alone.
- [ ] Animations stop with Reduce Motion (macOS, Windows) or with animations off (GNOME).
- [ ] Before/after screenshots in the pull request.
