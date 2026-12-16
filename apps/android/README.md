# Darvazeh for Android (planned)

Kotlin app with a `VpnService` that routes **only Iranian IP ranges** into the tunnel; everything else stays
direct. Packets are turned into proxy connections by the `tun` package of [core](../../core), built with
`gomobile bind` as an `.aar`. Tracked in the "Android" milestone.

- [ ] `core/tun` (tun2socks) and `gomobile` build in CI
- [ ] `VpnService` with Iranian ranges as routes, DNS through the tunnel for `.ir` domains
- [ ] Compose UI: connect/disconnect, server list
- [ ] Releases on GitHub and F-Droid first. Google Play requires traffic to the server to be encrypted, which
      free public proxies are not, so Play comes later with own/volunteer servers.
