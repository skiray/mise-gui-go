"""Draw the app icon: the connected-script Mgg mark on the dark rounded tile.

The mark is the original vector logo (resources/logo/mgg-script.svg): one
continuous stroke through M-g-g. The bezier path is flattened to a polyline,
stroked on a 4x supersampled canvas, then downscaled for smooth edges.

Run to regenerate resources/icon.png (1024x1024).
"""

import os

from PIL import Image, ImageDraw

SIZE = 1024
SS = 4                        # supersample factor for anti-aliasing
BG = (15, 23, 42, 255)        # theme BG (dark)
BORDER = (35, 53, 82, 255)    # theme Border (dark)
ACCENT = (34, 197, 94, 255)   # theme Accent (dark)
GRID = (35, 53, 82, 60)       # theme BackdropGrid, faded

TILE_RADIUS = 190             # same rounded tile as before
GRID_STEP = 128
STROKE = 28                   # at SIZE scale: a touch bolder than the logo's
                              # 14/512 so the thin script survives taskbar sizes
CONTENT = 0.74                # mark width as a share of the tile

# The Mgg mark: one continuous path in a 512 viewBox. Kept in sync with
# resources/logo/gen/gen_a.py, which generates it.
MARK_D = (
    "M 40 344 C 48 334, 56 318, 64 292 C 74 254, 82 192, 90 160 "
    "C 93 142, 105 142, 108 160 C 116 202, 130 276, 146 314 "
    "C 149 328, 159 328, 162 314 C 172 272, 186 194, 196 160 "
    "C 199 142, 211 142, 214 160 C 224 206, 236 280, 246 318 "
    "C 249 332, 258 334, 266 324 C 280 284, 310 258, 302 232 "
    "C 276 234, 272 256, 272 280 C 272 322, 292 332, 322 330 "
    "C 352 328, 372 320, 372 280 C 372 250, 362 216, 348 234 "
    "C 364 264, 370 310, 370 370 C 370 396, 368 416, 362 430 "
    "C 354 442, 332 438, 330 422 C 328 404, 348 370, 370 352 "
    "C 382 342, 392 336, 400 330 C 416 290, 424 258, 416 232 "
    "C 390 234, 386 256, 386 280 C 386 322, 406 332, 436 330 "
    "C 466 328, 486 320, 486 280 C 486 250, 476 216, 462 234 "
    "C 478 264, 484 310, 484 370 C 484 396, 482 416, 476 430 "
    "C 468 442, 446 438, 444 422 C 442 404, 462 370, 484 352 "
    "C 494 344, 500 332, 502 316"
)


def flatten(d, steps=28):
    """Sample an absolute M/C path into one polyline of points."""
    tokens = d.replace(",", " ").split()
    pts, i = [], 0
    while i < len(tokens):
        cmd = tokens[i]
        if cmd == "M":
            pts.append((float(tokens[i + 1]), float(tokens[i + 2])))
            i += 3
        elif cmd == "C":
            c = [float(t) for t in tokens[i + 1:i + 7]]
            p0 = pts[-1]
            for k in range(1, steps + 1):
                t, mt = k / steps, 1 - k / steps
                x = mt**3 * p0[0] + 3 * mt * mt * t * c[0] + 3 * mt * t * t * c[2] + t**3 * c[4]
                y = mt**3 * p0[1] + 3 * mt * mt * t * c[1] + 3 * mt * t * t * c[3] + t**3 * c[5]
                pts.append((x, y))
            i += 7
        else:
            raise ValueError("unsupported path command: " + cmd)
    return pts


def stroke_polyline(d, pts, width, color):
    # A disc at every sampled point: the capsule stroke has no joints to leave
    # hairline barbs, which PIL's line(joint="curve") does at this width.
    r = width // 2
    for x, y in pts:
        d.ellipse((x - r, y - r, x + r, y + r), fill=color)


def main():
    n = SIZE * SS
    img = Image.new("RGBA", (n, n), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)

    d.rounded_rectangle(
        (0, 0, n - 1, n - 1), radius=TILE_RADIUS * SS,
        fill=BG, outline=BORDER, width=10 * SS,
    )
    # A faint grid, like the app's backdrop.
    for x in range(0, n, GRID_STEP * SS):
        d.line((x, 0, x, n), fill=GRID, width=2 * SS)
    for y in range(0, n, GRID_STEP * SS):
        d.line((0, y, n, y), fill=GRID, width=2 * SS)

    # Fit the mark into a centred box on the tile.
    pts = flatten(MARK_D)
    xs = [p[0] for p in pts]
    ys = [p[1] for p in pts]
    x0, x1, y0, y1 = min(xs), max(xs), min(ys), max(ys)
    scale = CONTENT * n / (x1 - x0)
    ox = (n - (x1 - x0) * scale) / 2 - x0 * scale
    oy = (n - (y1 - y0) * scale) / 2 - y0 * scale
    placed = [(p[0] * scale + ox, p[1] * scale + oy) for p in pts]
    stroke_polyline(d, placed, STROKE * SS, ACCENT)

    # Keep only what is inside the rounded tile.
    mask = Image.new("L", (n, n), 0)
    ImageDraw.Draw(mask).rounded_rectangle(
        (0, 0, n - 1, n - 1), radius=TILE_RADIUS * SS, fill=255
    )
    img.putalpha(mask)

    out = img.resize((SIZE, SIZE), Image.LANCZOS)
    dst = os.path.normpath(os.path.join(
        os.path.dirname(os.path.abspath(__file__)), "..", "resources", "icon.png",
    ))
    out.save(dst, "PNG")
    print("wrote", dst, out.size)


if __name__ == "__main__":
    main()
