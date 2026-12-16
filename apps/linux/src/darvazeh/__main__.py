"""Entry point: `python -m darvazeh` opens the window; with arguments it is the command line."""
import sys


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    if argv:
        from .cli import main as cli_main
        return cli_main(argv)
    from .gui import main as gui_main
    gui_main()
    return 0


if __name__ == "__main__":
    sys.exit(main())
