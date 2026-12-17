<p align="center">
  <b>English</b> · <a href="ios.fa.md">فارسی</a>
</p>

# Darvazeh on iPhone and iPad (Shadowrocket)

There is no Darvazeh app for iPhone yet. Until there is, **Shadowrocket** can do the same job with the same
servers: every 30 minutes our [checker job](proxy-list.md) tests the free Iranian servers and publishes ready-made
Shadowrocket files. You add them once, and Shadowrocket picks the fastest working server by itself.

> As in the desktop apps, these are **free public proxies**. Their owners can see which sites you visit. HTTPS
> content stays encrypted, but **do not use them for banking, passwords or personal documents**. See
> [SECURITY.md](../SECURITY.md).

## What you need

- [Shadowrocket](https://apps.apple.com/app/shadowrocket/id932747118) from the App Store (a paid app; it needs an
  Apple ID of a country where it is sold).
- iOS 15 or later.

## 1. Add the config (recommended)

Pick one:

| | Only Iranian sites through Iran | Everything through Iran |
|---|---|---|
| Scan with the iPhone **Camera** | <img src="images/ios/qr-iran-sites.png" width="180" alt="QR: only Iranian sites"> | <img src="images/ios/qr-all-traffic.png" width="180" alt="QR: everything"> |
| Or copy this link into Shadowrocket | `https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/ios/iran.conf` | `https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/ios/all.conf` |

**Only Iranian sites** is what the desktop app does by default: `.ir` sites, well-known Iranian sites and every
Iranian IP address go through Iran; everything else uses your normal internet. Choose **everything** only if a site
still says it is not available from your country.

- **Camera**: the camera shows *Open in Shadowrocket*; tap it, then **Download** or **Use Config**.
- **Reading this page on the iPhone itself**: copy the link above, open Shadowrocket, go to the **Config** tab,
  tap **+**, paste the link and tap **Download**. Then tap the new file and choose **Use Config**.

## 2. Connect

1. On the **Home** tab, set **Global Routing** to **Config**.
2. Turn on the switch at the top. The first time, iOS asks to add a VPN configuration: tap **Allow**.
3. Open an Iranian site, for example [digikala.com](https://www.digikala.com).

The config has a group called **Iran** that tests the servers every 10 minutes (by opening digikala.com through
each one) and uses the fastest. You do not have to choose a server.

## 3. Keep the servers fresh

Free servers come and go, so the files are rewritten every 30 minutes.

- **Automatically, once a day**: in Shadowrocket, *Settings › Auto Update › Config*: turn on **Background update**
  and set the interval to **1 day**. iOS must allow it: *Settings › General › Background App Refresh › Shadowrocket*.
  The servers in the file are the ones that kept working all day, so most of them last until the next update.
- **By hand, when Iranian sites stop opening**: **Config** tab, swipe left on the Darvazeh file (or tap its ⓘ) and
  choose **Update**.

## Optional: the server list as a subscription

If you prefer to choose the server yourself, add the list as a subscription instead. It updates every hour on its
own (*Settings › Subscription › Background update*).

| Scan with the Camera | Or in Shadowrocket: **+** › Type **Subscribe** › URL |
|---|---|
| <img src="images/ios/qr-subscription.png" width="180" alt="QR: subscription"> | `https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/ios/subscription.txt` |

With a subscription and **Global Routing › Proxy**, *everything* goes through the server you pick. Use the config
above if you want only Iranian sites to go through Iran.

## Problems

| | |
|---|---|
| Iranian sites still say "403" or "not available in your region" | Update the config (step 3). If it keeps happening, use the **everything** config. |
| Everything is slow | You are probably on the **everything** config or **Proxy** routing. Use **only Iranian sites** and **Config** routing. |
| Shadowrocket says the download failed | Turn the switch off, then add or update the config again. |
| Which server am I using? | **Home** tab, tap the **Iran** group. |

## For developers

The files live on the [`proxy-list` branch](https://github.com/darvazeh/darvazeh/tree/proxy-list/ios) and are written
by `core/scan/shadowrocket.go`:

- `ios/iran.conf`, `ios/all.conf`: the best 40 socks5 and http servers (Shadowrocket has no SOCKS4), a `url-test`
  group, and rules (`DOMAIN-SUFFIX,ir`, the app's `iran_domains`, `GEOIP,IR`, `FINAL,DIRECT`).
- `ios/subscription.txt`: base64 of one Shadowrocket share link per server
  (`socks://` or `http://` + base64 of `host:port` + `?remarks=name`).
- The QR codes in `docs/images/ios/` never change: they hold `shadowrocket://config/add/<url>` and
  `shadowrocket://add/<url>`, and the files behind those URLs are what gets updated.
