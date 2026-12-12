"""Draw the app icon: a dark rounded tile with a CLI prompt mark.

Run once to regenerate resources/icon.png (1024x1024).
"""

from PIL import Image, ImageDraw

SIZE = 1024
BG = (15, 23, 42, 255)        # theme BG (dark)
BORDER = (35, 53, 82, 255)    # theme Border (dark)
ACCENT = (34, 197, 94, 255)   # theme Accent (dark)
SOFT = (148, 163, 184, 255)   # theme TextMuted (dark)


def rounded_tile() -> Image.Image:
    img = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((0, 0, SIZE - 1, SIZE - 1), radius=190, fill=BG, outline=BORDER, width=10)
    # A faint grid, like the app's backdrop.
    for x in range(0, SIZE, 128):
        d.line((x, 0, x, SIZE), fill=(35, 53, 82, 60), width=2)
    for y in range(0, SIZE, 128):
        d.line((0, y, SIZE, y), fill=(35, 53, 82, 60), width=2)
    # Cover the grid outside the rounded tile.
    mask = Image.new("L", (SIZE, SIZE), 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, SIZE - 1, SIZE - 1), radius=190, fill=255)
    img.putalpha(mask)
    return img


def draw_prompt(img: Image.Image) -> None:
    d = ImageDraw.Draw(img)
    cx, cy = SIZE // 2, SIZE // 2
    # ">" chevron.
    stroke = 54
    left, right = cx - 250, cx + 10
    top, bottom = cy - 150, cy + 150
    d.line((left, top, right, cy), fill=ACCENT, width=stroke, joint="curve")
    d.line((right, cy, left, bottom), fill=ACCENT, width=stroke, joint="curve")
    for x, y in ((left, top), (right, cy), (left, bottom)):
        d.ellipse((x - stroke // 2, y - stroke // 2, x + stroke // 2, y + stroke // 2), fill=ACCENT)
    # The cursor bar after the prompt.
    d.rounded_rectangle((cx + 90, cy + 70, cx + 330, cy + 124), radius=27, fill=SOFT)


def main() -> None:
    img = rounded_tile()
    draw_prompt(img)
    out = r"D:\work\go-lang\mise-gui-go\mise-gui\resources\icon.png"
    img.save(out, "PNG")
    print("wrote", out, img.size)


if __name__ == "__main__":
    main()
