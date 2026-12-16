# Darvazeh for Linux

The Linux app: a background relay (`systemd --user` service) plus a GTK 4 window (libadwaita when installed) and a command line.
Python standard library only, no root needed. Works on SteamOS (Steam Deck), KDE and GNOME.

Install from the repository root with `./scripts/install.sh`. See the [main README](../../README.md)
for usage and [docs/how-it-works.md](../../docs/how-it-works.md) for the design.

Development:

```bash
cd apps/linux
pip install pytest ruff
pytest -q && ruff check .
```

The service speaks the local API in [docs/api.md](../../docs/api.md). The Go core in [`core/`](../../core)
implements the same API and will replace the Python service once it reaches parity; the GTK window and the
command line will keep working unchanged.
