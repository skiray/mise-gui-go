"""Generate the connected-script Mgg logo path and write an SVG."""

import os
import tempfile

DRAFT = os.path.join(tempfile.gettempdir(), "logo-draft")

TOP = 224      # bowl top (x-height line)
BASE = 330     # baseline
R = 50         # bowl radius
STEM = 48      # stem offset right of bowl centre

def m_path():
    return (
        "M 40 344 "
        "C 48 334, 56 318, 64 292 "
        "C 74 254, 82 192, 90 160 "
        "C 93 142, 105 142, 108 160 "
        "C 116 202, 130 276, 146 314 "
        "C 149 328, 159 328, 162 314 "
        "C 172 272, 186 194, 196 160 "
        "C 199 142, 211 142, 214 160 "
        "C 224 206, 236 280, 246 318 "
        "C 249 332, 258 334, 266 324"
    )

def rise(ex, ey, cx):
    tlx, tly = cx - 20, TOP + 8
    return f"C {ex + 16} {ey - 40}, {tlx + 8} {TOP + 34}, {tlx} {tly}"

def bowl(cx):
    tlx, tly = cx - 20, TOP + 8
    lx, ly = cx - R, BASE - R          # left of bowl
    bx, by = cx, BASE                  # bottom
    rx, ry = cx + R, BASE - R          # right of bowl
    trx, try_ = cx + 26, TOP + 10      # top-right closing point
    return (
        f"C {tlx - 26} {tly + 2}, {lx} {ly - 24}, {lx} {ly} "
        f"C {lx} {BASE - 8}, {cx - 30} {BASE + 2}, {bx} {by} "
        f"C {cx + 30} {BASE - 2}, {rx} {BASE - 10}, {rx} {ry} "
        f"C {rx} {TOP + 26}, {trx + 14} {TOP - 8}, {trx} {try_}"
    )

def stem_tail(cx, last):
    s = cx + STEM
    down = (
        f"C {s - 6} {TOP + 40}, {s} {BASE - 20}, {s} {BASE + 40} "
        f"C {s} {BASE + 66}, {s - 2} {BASE + 86}, {s - 8} {BASE + 100} "
        f"C {s - 16} {BASE + 112}, {s - 38} {BASE + 108}, {s - 40} {BASE + 92} "
        f"C {s - 42} {BASE + 74}, {s - 22} {BASE + 40}, {s} {BASE + 22}"
    )
    if last:
        # upward flick, no connector
        return down + f" C {s + 10} {BASE + 14}, {s + 16} {BASE + 2}, {s + 18} {BASE - 14}"
    # connector rising to the next bowl
    return down + f" C {s + 12} {BASE + 12}, {s + 22} {BASE + 6}, {s + 30} {BASE}"

def mgg_path():
    g1, g2 = 322, 436
    parts = [m_path()]
    parts.append(rise(264, 324, g1))
    parts.append(bowl(g1))
    parts.append(stem_tail(g1, last=False))
    # connector continues into g2's rise (ends exactly at g1's exit point)
    parts.append(rise(400, 330, g2))
    parts.append(bowl(g2))
    parts.append(stem_tail(g2, last=True))
    return " ".join(parts)

SVG = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" width="512" height="512">
  <rect width="512" height="512" fill="{bg}"/>
  <g transform="translate({dx},{dy})">
    <path d="{d}" fill="none" stroke="{fg}" stroke-width="14"
          stroke-linecap="round" stroke-linejoin="round"/>
  </g>
</svg>
"""

if __name__ == "__main__":
    d = mgg_path()
    svg = SVG.format(bg="#0F172A", fg="#22C55E", dx=0, dy=-42, d=d)
    os.makedirs(DRAFT, exist_ok=True)
    with open(os.path.join(DRAFT, "a2.svg"), "w", encoding="utf-8") as f:
        f.write(svg)
    print("ok")
