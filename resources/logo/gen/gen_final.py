"""Generate the final logo deliverables into resources/logo/.

Outputs:
  mgg-script.svg / mgg-script-512.png      hand-written single-stroke Mgg (vector, currentColor)
  mgg-geometric.svg / mgg-geometric-mono.svg / mgg-geometric-512.png
                                           minimal geometric MGG (white M + green GG)
  mgg-segoe-caps-512.png (+ -light)        Segoe Script "MGG"
  mgg-segoe-swash-512.png (+ -light)       Segoe Script "Mgg" + green swash
  mgg-gabriola-swash-512.png               Gabriola "Mgg" + green swash
  README.md                                what these are + how to regenerate
"""

import os
import subprocess
import sys
import tempfile

from PIL import Image, ImageDraw, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
DRAFT = os.path.join(tempfile.gettempdir(), "logo-draft")
OUT = os.path.normpath(os.path.join(HERE, ".."))
EDGE = os.environ.get("MSEDGE", r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe")

GREEN = "#22C55E"
NAVY = "#182235"   # theme Text (light side)
WHITE = "#F8FAFC"  # theme Text (dark side)

sys.path.insert(0, HERE)
import gen_a  # noqa: E402  (provides mgg_path)

os.makedirs(OUT, exist_ok=True)
os.makedirs(DRAFT, exist_ok=True)

SCRIPT_SVG = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
  <!-- mise gui go mark: one continuous stroke, Mgg. Regenerate: logo-draft/gen_a.py -->
  <g transform="translate(-15,-42)">
    <path d="{d}" fill="none" stroke="{stroke}" stroke-width="14"
          stroke-linecap="round" stroke-linejoin="round"/>
  </g>
</svg>
"""

GEO_TWO_TONE = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
  <!-- mise gui go mark: minimal geometric MGG. White M + accent GG (dark-theme colours). -->
  <g transform="translate(-12,0)">
    <path d="M 40 340 L 80 170 L 140 340 L 200 170 L 240 340"
          fill="none" stroke="#F8FAFC" stroke-width="22"
          stroke-linecap="round" stroke-linejoin="round"/>
    <g fill="none" stroke="#22C55E" stroke-width="22" stroke-linecap="round" stroke-linejoin="round">
      <path d="M 359 246 A 55 55 0 1 0 375 285 L 312 285"/>
      <path d="M 481 246 A 55 55 0 1 0 497 285 L 434 285"/>
    </g>
  </g>
</svg>
"""

GEO_MONO = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
  <!-- mise gui go mark, single colour: stroke follows currentColor. -->
  <g transform="translate(-12,0)" fill="none" stroke="currentColor" stroke-width="22"
     stroke-linecap="round" stroke-linejoin="round">
    <path d="M 40 340 L 80 170 L 140 340 L 200 170 L 240 340"/>
    <path d="M 359 246 A 55 55 0 1 0 375 285 L 312 285"/>
    <path d="M 481 246 A 55 55 0 1 0 497 285 L 434 285"/>
  </g>
</svg>
"""


def write(path, text):
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
    print("wrote", path)


def edge_png(svg_text, png_path, size=512):
    """Render an SVG string to a transparent PNG via headless Edge."""
    tmp = os.path.join(DRAFT, "final-export.svg")
    write(tmp, svg_text)
    args = [
        EDGE, "--headless", "--disable-gpu",
        "--default-background-color=00000000",
        "--screenshot=" + png_path,
        "--window-size=%d,%d" % (size, size),
        "file:///" + tmp.replace("\\", "/"),
    ]
    subprocess.run(args, check=True, capture_output=True)
    im = Image.open(png_path)
    if im.getextrema()[3][0] == 255 and im.getextrema()[3][1] == 255:
        raise SystemExit("render came out fully opaque: " + png_path)
    print("wrote", png_path, im.size)


# --- vector sources -------------------------------------------------------
write(os.path.join(OUT, "mgg-script.svg"),
      SCRIPT_SVG.format(d=gen_a.mgg_path(), stroke="currentColor"))
write(os.path.join(OUT, "mgg-geometric.svg"), GEO_TWO_TONE)
write(os.path.join(OUT, "mgg-geometric-mono.svg"), GEO_MONO)

# --- raster exports of the vector marks -----------------------------------
edge_png(SCRIPT_SVG.format(d=gen_a.mgg_path(), stroke=GREEN),
         os.path.join(OUT, "mgg-script-512.png"))
edge_png(GEO_TWO_TONE, os.path.join(OUT, "mgg-geometric-512.png"))


# --- font-based marks ------------------------------------------------------
W = H = 2048  # 4x supersample, downscaled to 512

def qbez(p0, p1, p2, n=60):
    pts = []
    for i in range(n + 1):
        t = i / n
        pts.append((
            (1 - t) ** 2 * p0[0] + 2 * (1 - t) * t * p1[0] + t ** 2 * p2[0],
            (1 - t) ** 2 * p0[1] + 2 * (1 - t) * t * p1[1] + t ** 2 * p2[1],
        ))
    return pts

def draw_stroke(d, pts, width, color):
    d.line(pts, fill=color, width=width, joint="curve")
    for p in (pts[0], pts[-1]):
        d.ellipse((p[0] - width / 2, p[1] - width / 2, p[0] + width / 2, p[1] + width / 2), fill=color)

def fit_font(font_path, text, max_w):
    size = 1200
    while size > 20:
        f = ImageFont.truetype(font_path, size)
        if f.getlength(text) <= max_w:
            return f
        size -= 8
    return f

def font_png(font_path, text, hexcolor, swash, out_name):
    img = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    font = fit_font(font_path, text, 1600)
    d.text((W // 2, H // 2 - (280 if swash else 80)), text, font=font,
           fill=hexcolor, anchor="mm")
    if swash:
        draw_stroke(d, qbez((480, 1560), (1024, 1760), (1568, 1450)), 44, GREEN)
    img = img.resize((512, 512), Image.LANCZOS)
    path = os.path.join(OUT, out_name)
    img.save(path, "PNG")
    print("wrote", path)

SEGOE = r"C:\Windows\Fonts\segoesc.ttf"
GABRIOLA = r"C:\Windows\Fonts\Gabriola.ttf"

font_png(SEGOE, "MGG", WHITE, False, "mgg-segoe-caps-512.png")
font_png(SEGOE, "MGG", NAVY, False, "mgg-segoe-caps-light-512.png")
font_png(SEGOE, "Mgg", WHITE, True, "mgg-segoe-swash-512.png")
font_png(SEGOE, "Mgg", NAVY, True, "mgg-segoe-swash-light-512.png")
font_png(GABRIOLA, "Mgg", GREEN, True, "mgg-gabriola-swash-512.png")

README = """# Logo 资源

`mise gui go` 的标识（MGG 主题）。矢量源优先，PNG 用于不方便内联 SVG 的场合。

| 文件 | 内容 | 用法 |
|---|---|---|
| `mgg-script.svg` | 手写连笔 “Mgg”，一笔画 | `stroke="currentColor"`，颜色随宿主环境 |
| `mgg-geometric.svg` | 极简几何 “MGG”（白 M + 绿 GG） | 双色固定（深色主题配色） |
| `mgg-geometric-mono.svg` | 同上，单色版 | `stroke="currentColor"` |
| `mgg-script-512.png` | 连笔款，绿色，透明底 | README / 聊天场景 |
| `mgg-geometric-512.png` | 几何款，透明底 | README / 聊天场景 |
| `mgg-segoe-caps-512.png` / `-light-` | Segoe Script “MGG”，白字 / 深字 | 白字配深底，深字（`#182235`）配浅底 |
| `mgg-segoe-swash-512.png` / `-light-` | Segoe Script “Mgg” + 绿色弧线 | 同上 |
| `mgg-gabriola-swash-512.png` | Gabriola（花饰衬线）+ 绿色弧线 | 深浅底通用（绿色） |

配色取自 `internal/view/theme/theme.go`：Accent `#22C55E`（深）/ `#16A34A`（浅），
Text `#F8FAFC`（深）/ `#182235`（浅），底色 `#0F172A`。

再生成：脚本暂存在系统临时目录 `logo-draft/`（`gen_a.py` 生成连笔路径，
`gen_final.py` 导出全部文件）；几何款直接手写坐标，字体款依赖本机
`segoesc.ttf`（Segoe Script）与 `Gabriola.ttf`。
"""
write(os.path.join(OUT, "README.md"), README)
print("done")
