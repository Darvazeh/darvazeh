# Use your own server (recommended)

Free public proxies are slow, short-lived and not private. A small virtual server (VPS) in an Iranian data center fixes all three and costs little per month.

## Easiest: an SSH tunnel (nothing to install on the server)

On your computer:

```bash
ssh -N -D 127.0.0.1:1080 user@YOUR_IRANIAN_SERVER
```

Then add `socks5://127.0.0.1:1080` in Darvazeh (*Servers → add*), or on the command line:

```bash
echo socks5://127.0.0.1:1080 >> ~/.local/share/darvazeh/custom_proxies.txt
darvazeh update
```

Darvazeh tests it like any other server (it must open an Iranian site and exit from an Iranian IP) and prefers it when it is the fastest.

## A permanent SOCKS5 proxy on the server

Install any SOCKS5 server (for example `dante-server` or `3proxy`) with **username/password or an IP allow-list**. Never leave it open to the whole internet: open proxies get abused within hours.

> Darvazeh currently supports SOCKS5 without authentication, so the SSH tunnel above is the safest option until authenticated proxies are supported.

---

## سرور شخصی (فارسی)

پروکسی‌های رایگان کند، موقتی و ناامن هستند. یک سرور مجازی کوچک در دیتاسنتر ایران هر سه مشکل را حل می‌کند. ساده‌ترین راه، تونل SSH است:

```bash
ssh -N -D 127.0.0.1:1080 user@YOUR_IRANIAN_SERVER
```

بعد در دروازه `socks5://127.0.0.1:1080` را اضافه کنید.
