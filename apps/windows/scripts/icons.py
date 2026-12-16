"""Draws the Windows app and tray icons in the Firouzeh brand (docs/design.md).

    python3 apps/windows/scripts/icons.py

Needs Pillow. The gate is the logo: a Persian pointed arch with a gold doorway,
drawn from the same two paths as the Linux and macOS apps (24 x 24 units).
Tray icons differ in shape, not only colour: off is an empty frame, connecting
half fills the doorway, on is the full turquoise and gold gate.
"""
import os
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "..", "src", "Darvazeh", "Assets")

FIROUZEH, GOLD, LAPIS, CHALK = "#1a9e9a", "#e9c46a", "#14315f", "#f4efe2"
SS = 16  # supersampling


def bez(p0, p1, p2, p3, n=24):
    pts = []
    for i in range(1, n + 1):
        t = i / n
        a, b, c, d = (1 - t) ** 3, 3 * (1 - t) ** 2 * t, 3 * (1 - t) * t ** 2, t ** 3
        pts.append((a * p0[0] + b * p1[0] + c * p2[0] + d * p3[0], a * p0[1] + b * p1[1] + c * p2[1] + d * p3[1]))
    return pts


# M4 22V13C4 8.5 8 6 12 2C16 6 20 8.5 20 13V22Z
ARCH = [(4, 22), (4, 13)] + bez((4, 13), (4, 8.5), (8, 6), (12, 2)) + bez((12, 2), (16, 6), (20, 8.5), (20, 13)) + [(20, 22)]
# M8.5 22V14.5C8.5 12.3 10.4 10.7 12 9C13.6 10.7 15.5 12.3 15.5 14.5V22Z
DOOR = [(8.5, 22), (8.5, 14.5)] + bez((8.5, 14.5), (8.5, 12.3), (10.4, 10.7), (12, 9)) + bez((12, 9), (13.6, 10.7), (15.5, 12.3), (15.5, 14.5)) + [(15.5, 22)]


def gate(size, arch, door=None, door_part=1.0, box=(0, 0, 24, 24), bg=None, radius=0.0):
    """Renders the gate into a size x size RGBA image. box is the 24-unit area mapped to the image."""
    s = size * SS
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    if bg:
        d.rounded_rectangle((0, 0, s - 1, s - 1), radius=radius * s, fill=bg)
    x0, y0, x1, y1 = box
    k = s / (x1 - x0)
    tr = lambda pts: [((x - x0) * k, (y - y0) * k) for x, y in pts]
    d.polygon(tr(ARCH), fill=arch)
    d.polygon(tr(DOOR), fill=(0, 0, 0, 0) if not bg else bg)  # cut the doorway out
    if door:
        layer = Image.new("RGBA", (s, s), (0, 0, 0, 0))
        ImageDraw.Draw(layer).polygon(tr(DOOR), fill=door)
        if door_part < 1.0:  # only the lower part of the doorway
            cut = int((9 + (22 - 9) * (1 - door_part) - y0) * k)
            ImageDraw.Draw(layer).rectangle((0, 0, s, cut), fill=(0, 0, 0, 0))
        img.alpha_composite(layer)
    return img.resize((size, size), Image.LANCZOS)


def ico(name, frames):
    path = os.path.join(OUT, name)
    imgs = [frames(n) for n in (16, 20, 24, 32, 40, 48, 64, 256)]
    imgs[-1].save(path, format="ICO", sizes=[i.size for i in imgs], append_images=imgs[:-1])


TRAY = (1, 1, 23, 23)  # a little tighter than the 24-unit box so 16 px stays legible
ico("on.ico", lambda n: gate(n, FIROUZEH, GOLD, box=TRAY))
ico("busy.ico", lambda n: gate(n, GOLD, GOLD, door_part=0.45, box=TRAY))
ico("off-dark.ico", lambda n: gate(n, "#ffffff", box=TRAY))
ico("off-light.ico", lambda n: gate(n, "#1b1b1b", box=TRAY))

APP = (-3, -2.5, 27, 27.5)  # gate on a lapis tile
ico("app.ico", lambda n: gate(n, FIROUZEH, GOLD, box=APP, bg=LAPIS, radius=0.22))
gate(128, FIROUZEH, GOLD).save(os.path.join(OUT, "logo.png"))
