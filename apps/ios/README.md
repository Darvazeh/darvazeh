# Darvazeh for iPhone (planned)

> Until this app exists, iPhone users use Shadowrocket with the config the proxy-list job publishes every
> 30 minutes: [docs/ios.md](../../docs/ios.md).

SwiftUI app with a Network Extension (`NEPacketTunnelProvider`) that routes only Iranian IP ranges, using
[core](../../core) built with `gomobile bind` as `Darvazeh.xcframework`. Tracked in the "iOS" milestone.

- [ ] Apple Developer account **enrolled as an organization**: App Store guideline 5.4 only accepts VPN apps
      from organizations
- [ ] Keep the extension under the ~50 MB memory limit
- [ ] Store text: "Iranians abroad reaching their own Iranian online services". Apps marketed as bypassing
      geo-restrictions have been rejected under 5.4
- [ ] TestFlight, then the App Store
