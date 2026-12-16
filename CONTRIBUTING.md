# Contributing to Darvazeh

**English** · [فارسی](#فارسی)

Thanks for helping! The most useful contributions right now:

1. **Site reports**: an Iranian website that still shows *access denied* while connected. Use the [site report form](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml).
2. **Other desktops**: testing and fixes for GNOME, other distros, and other browsers.
3. **Translations** of the app and docs.

## Repository layout

| Path | What |
|---|---|
| `core/` | Go core shared by every platform: server lists, checks, relay, local API |
| `apps/linux/` | Linux app (Python + GTK 4), today's shipping version |
| `apps/windows/`, `apps/macos/`, `apps/ios/`, `apps/android/` | coming; each is a thin UI on top of `core/` |
| `docs/` | design notes and the [local API](docs/api.md) every app talks to |
| `assets/` | logo, banner, screenshots shared by all apps |

## Development

Linux app:

```bash
git clone https://github.com/darvazeh/darvazeh
cd darvazeh/apps/linux
python3 -m venv .venv && . .venv/bin/activate
pip install -e ".[dev]"
pytest -q
ruff check .
PYTHONPATH=src python3 -m darvazeh          # window
PYTHONPATH=src python3 -m darvazeh service  # background relay in the foreground
```

The Linux app has **no runtime dependencies** besides Python 3.10+, `curl` and PyGObject (GTK 4). Please keep it that way.

Core (Go 1.22+):

```bash
cd core
go test ./...
go run ./cmd/darvazehd   # serves the PAC file and the API on 127.0.0.1:8899
```

## Pull requests

- One topic per PR, with a short description of how you tested it.
- Never commit real proxy lists, personal IPs, logs or screenshots with personal data.
- Run the checks for the part you changed (`pytest` and `ruff check .` in `apps/linux`, `go test ./...` in `core`). CI runs them for every folder a PR touches.

---

## فارسی

ممنون که کمک می‌کنید! مفیدترین کمک‌ها در حال حاضر:

1. **گزارش سایت**: سایت ایرانی‌ای که با وجود اتصال، هنوز خطای «عدم دسترسی» می‌دهد. از [فرم گزارش سایت](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml) استفاده کنید.
2. **دسکتاپ‌های دیگر**: تست و رفع مشکل روی GNOME، توزیع‌های دیگر و مرورگرهای دیگر.
3. **ترجمه**ی برنامه و مستندات.

لطفاً هیچ‌وقت لیست پروکسی، IP شخصی، لاگ یا اسکرین‌شاتی که اطلاعات شخصی دارد را کامیت نکنید.
