# Contributing to Darvazeh

**English** · [فارسی](#فارسی)

Thanks for helping! The most useful contributions right now:

1. **Site reports**: an Iranian website that still shows *access denied* while connected. Use the [site report form](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml).
2. **Other desktops**: testing and fixes for GNOME, other distros, and other browsers.
3. **Translations** of the app and docs.

## Development

```bash
git clone https://github.com/darvazeh/darvazeh
cd darvazeh
python3 -m venv .venv && . .venv/bin/activate
pip install -e ".[dev]"
pytest -q
ruff check .
PYTHONPATH=src python3 -m darvazeh          # window
PYTHONPATH=src python3 -m darvazeh service  # background relay in the foreground
```

The app has **no runtime dependencies** besides Python 3.10+, `curl` and PyGObject (GTK 4). Please keep it that way.

## Pull requests

- One topic per PR, with a short description of how you tested it.
- Never commit real proxy lists, personal IPs, logs or screenshots with personal data.
- Run `pytest` and `ruff check .` before pushing. CI runs both.

---

## فارسی

ممنون که کمک می‌کنید! مفیدترین کمک‌ها در حال حاضر:

1. **گزارش سایت**: سایت ایرانی‌ای که با وجود اتصال، هنوز خطای «عدم دسترسی» می‌دهد. از [فرم گزارش سایت](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml) استفاده کنید.
2. **دسکتاپ‌های دیگر**: تست و رفع مشکل روی GNOME، توزیع‌های دیگر و مرورگرهای دیگر.
3. **ترجمه**ی برنامه و مستندات.

لطفاً هیچ‌وقت لیست پروکسی، IP شخصی، لاگ یا اسکرین‌شاتی که اطلاعات شخصی دارد را کامیت نکنید.
