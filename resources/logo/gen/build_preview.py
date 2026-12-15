"""Build the logo preview page (Chinese) with inline SVGs + published PNGs."""

import os
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import gen_a

D = gen_a.mgg_path()

def script_svg(color, size=120):
    return (f'<svg viewBox="0 0 512 512" style="color:{color};width:{size}px;height:{size}px" '
            f'fill="none"><g transform="translate(-15,-42)"><path d="{D}" '
            f'stroke="currentColor" stroke-width="14" stroke-linecap="round" '
            f'stroke-linejoin="round"/></g></svg>')

def geo_svg(m, g, size=120):
    return (f'<svg viewBox="0 0 512 512" style="color:{g};width:{size}px;height:{size}px" fill="none">'
            f'<g transform="translate(-12,0)">'
            f'<path d="M 40 340 L 80 170 L 140 340 L 200 170 L 240 340" stroke="{m}" '
            f'stroke-width="22" stroke-linecap="round" stroke-linejoin="round"/>'
            f'<g stroke="currentColor" stroke-width="22" stroke-linecap="round" stroke-linejoin="round">'
            f'<path d="M 359 246 A 55 55 0 1 0 375 285 L 312 285"/>'
            f'<path d="M 481 246 A 55 55 0 1 0 497 285 L 434 285"/></g></g></svg>')

def card(bg, inner, label, sub=""):
    return (f'<div class="card"><div class="bg {bg}">{inner}</div>'
            f'<div class="cap"><b>{label}</b>{f"<span>{sub}</span>" if sub else ""}</div></div>')

HTML = f"""<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>MGG Logo 方案 · mise gui go</title>
<style>
:root{{--bg:#0A1220;--panel:#101A2B;--panel2:#16243B;--border:#233552;--text:#F8FAFC;
--muted:#94A3B8;--accent:#22C55E;--accentl:#16A34A;--navy:#182235;--lpanel:#F7FAFE;--lborder:#D7E0EC}}
*{{box-sizing:border-box;margin:0;padding:0}}
body{{background:linear-gradient(160deg,#0A1220,#0F172A 55%,#08111E);color:var(--text);
font-family:"Segoe UI",system-ui,sans-serif;padding:52px 20px 90px}}
.wrap{{max-width:1060px;margin:0 auto}}
h1{{font-size:27px;font-weight:600}} h1 em{{color:var(--accent);font-style:normal}}
.lead{{color:var(--muted);margin:10px 0 40px;font-size:14.5px;line-height:1.7;max-width:760px}}
h2{{font-size:19px;margin:46px 0 6px}} h2 small{{color:var(--muted);font-weight:400;margin-left:10px;font-size:13px}}
.desc{{color:var(--muted);font-size:13.5px;line-height:1.6;margin-bottom:16px;max-width:760px}}
.cards{{display:grid;grid-template-columns:repeat(auto-fit,minmax(310px,1fr));gap:18px}}
.card{{background:var(--panel);border:1px solid var(--border);border-radius:16px;overflow:hidden}}
.bg{{height:170px;display:flex;align-items:center;justify-content:center}}
.bg.dark{{background:radial-gradient(120% 140% at 20% 0%,#16243B,#0F172A 60%,#0B1424)}}
.bg.light{{background:var(--lpanel)}}
.mk{{width:120px;height:120px}}
.cap{{padding:12px 16px;border-top:1px solid var(--border);display:flex;justify-content:space-between;align-items:baseline;gap:8px}}
.cap b{{font-size:14px;font-weight:600}} .cap span{{color:var(--muted);font-size:12px}}
.tiles{{display:flex;gap:26px;flex-wrap:wrap;align-items:center;margin-top:18px}}
.tile{{width:148px;text-align:center}}
.tile .sq{{width:148px;height:148px;border-radius:34px;display:flex;align-items:center;justify-content:center;
box-shadow:0 10px 30px rgba(0,0,0,.35)}}
.tile .sq.dk{{background:linear-gradient(150deg,#16243B,#0B1424);border:1px solid #35507A}}
.tile .sq.gr{{background:linear-gradient(150deg,#14532D,#166534);border:1px solid #22C55E}}
.tile .sq.lt{{background:linear-gradient(150deg,#FFFFFF,#E8EEF7);border:1px solid var(--lborder)}}
.tile p{{color:var(--muted);font-size:12px;margin-top:9px}}
.sq .mk{{width:94px;height:94px}}
.lock{{display:flex;align-items:center;gap:18px;background:var(--panel);border:1px solid var(--border);
border-radius:16px;padding:26px 30px;margin-top:18px}}
.lock .mk{{width:72px;height:72px}}
.lock .word{{font-size:30px;font-weight:600;letter-spacing:.4px}}
.lock .word i{{color:var(--accent);font-style:normal}}
.lock small{{display:block;color:var(--muted);font-size:13px;margin-top:5px;letter-spacing:2.5px}}
.sizes{{display:flex;align-items:flex-end;gap:40px;margin-top:18px;background:var(--panel);
border:1px solid var(--border);border-radius:16px;padding:26px 30px}}
.sizes .it{{text-align:center}} .sizes p{{color:var(--muted);font-size:11.5px;margin-top:8px}}
.note{{background:var(--panel);border:1px solid var(--border);border-left:3px solid var(--accent);
border-radius:12px;padding:14px 18px;color:var(--muted);font-size:13px;line-height:1.7;margin-top:14px}}
code{{background:#1A2A43;border-radius:5px;padding:1px 7px;font-family:Consolas,monospace;font-size:12px;color:#7DD3FC}}
.row2{{display:grid;grid-template-columns:1fr 1fr;gap:18px}}
@media(max-width:760px){{.row2{{grid-template-columns:1fr}}}}
</style></head><body><div class="wrap">
<h1>MGG Logo 方案 <em>· mise gui go</em></h1>
<p class="lead">四个方向的候选标识：①手写连笔与④极简几何为原创矢量（SVG，改色缩放无损，颜色跟随
<code>currentColor</code>）；②③基于本机字体渲染的透明 PNG。配色取自应用主题：
Accent <code>#22C55E</code> / Text <code>#F8FAFC</code> / 底色 <code>#0F172A</code>。
正式文件已存到 <code>resources/logo/</code>。</p>

<h2>方案一 · 手写连笔「Mgg」<small>原创矢量 · 一笔画 · 签名感</small></h2>
<p class="desc">整条路径一笔完成，M 的收笔直接连进 g 的碗部，两个 g 的下伸环收尾上挑。
草写节奏、辨识度高；笔画数少，缩小后仍可认。</p>
<div class="cards">
{card('dark', script_svg('#22C55E'), '深色底 · Accent 绿', '主题默认场景')}
{card('light', script_svg('#16A34A'), '浅色底 · Accent 绿（浅）', '浅色主题')}
</div>

<h2>方案二 · Segoe Script 手写体<small>Windows 自带字体 · 透明 PNG</small></h2>
<p class="desc">系统字体 <code>segoesc.ttf</code> 渲染，自然手写感、可读性最好；弧线款添了一点亲和力。
依赖字体，交付为 PNG（深/浅两套已备）。</p>
<div class="cards">
{card('dark', '<img class="mk" style="width:190px;height:auto" src="mgg-segoe-caps-512.png">', '大写 MGG', '白字 · 深底')}
{card('light', '<img class="mk" style="width:190px;height:auto" src="mgg-segoe-caps-light-512.png">', '大写 MGG', '深字 · 浅底')}
{card('dark', '<img class="mk" style="width:190px;height:auto" src="mgg-segoe-swash-512.png">', 'Mgg + 弧线', '白字 · 深底')}
{card('light', '<img class="mk" style="width:190px;height:auto" src="mgg-segoe-swash-light-512.png">', 'Mgg + 弧线', '深字 · 浅底')}
</div>

<h2>方案三 · Gabriola 花饰衬线<small>Windows 自带字体 · 透明 PNG</small></h2>
<p class="desc">书法衬线风格，笔画有粗细对比、字尾带花饰钩，比方案二更「艺术字」；绿色单色在深浅底都成立。</p>
<div class="cards">
{card('dark', '<img class="mk" style="width:190px;height:auto" src="mgg-gabriola-swash-512.png">', '深色底')}
{card('light', '<img class="mk" style="width:190px;height:auto" src="mgg-gabriola-swash-512.png">', '浅色底')}
</div>

<h2>方案四 · 极简几何「MGG」<small>原创矢量 · 等宽线条 · 最简约</small></h2>
<p class="desc">圆头等宽线条：M 是折线，G 是圆环加横杠，白 M + 绿 GG 的双色分工呼应应用的主题色；
缩小到 16px 依然清晰，最适合做应用图标。</p>
<div class="cards">
{card('dark', geo_svg('#F8FAFC', '#22C55E'), '深色底 · 双色', '白 M + 绿 GG')}
{card('light', geo_svg('#182235', '#16A34A'), '浅色底 · 双色', '深 M + 绿 GG（浅）')}
{card('dark', geo_svg('#F8FAFC', '#F8FAFC'), '深色底 · 单色', 'currentColor')}
</div>

<h2>做成应用图标的样子<small>圆角 tile 模拟</small></h2>
<div class="tiles">
<div class="tile"><div class="sq dk">{geo_svg('#F8FAFC','#22C55E',94)}</div><p>几何款 · 深色 tile</p></div>
<div class="tile"><div class="sq gr">{geo_svg('#FFFFFF','#A7F3D0',94)}</div><p>几何款 · 绿色 tile</p></div>
<div class="tile"><div class="sq dk">{script_svg('#22C55E',94)}</div><p>连笔款 · 深色 tile</p></div>
<div class="tile"><div class="sq lt">{geo_svg('#182235','#16A34A',94)}</div><p>几何款 · 浅色 tile</p></div>
</div>

<h2>横排组合与最小尺寸</h2>
<div class="lock">
{script_svg('#22C55E',72)}
<div><div class="word">mise gui <i>go</i></div><small>WINDOWS FRONTEND FOR MISE</small></div>
</div>
<div class="sizes">
<div class="it"><div>{geo_svg('#F8FAFC','#22C55E',128)}</div><p>128px</p></div>
<div class="it"><div>{geo_svg('#F8FAFC','#22C55E',64)}</div><p>64px</p></div>
<div class="it"><div>{geo_svg('#F8FAFC','#22C55E',32)}</div><p>32px</p></div>
<div class="it"><div>{geo_svg('#F8FAFC','#22C55E',16)}</div><p>16px（favicon）</p></div>
<div class="it"><div>{script_svg('#22C55E',128)}</div><p>连笔款 128px</p></div>
<div class="it"><div>{script_svg('#22C55E',32)}</div><p>连笔款 32px</p></div>
</div>

<div class="note">交付文件（<code>resources/logo/</code>）：<code>mgg-script.svg/.png</code> ·
<code>mgg-geometric.svg / -mono.svg / .png</code> ·
<code>mgg-segoe-caps-512.png(+light)</code> · <code>mgg-segoe-swash-512.png(+light)</code> ·
<code>mgg-gabriola-swash-512.png</code>，另有 <code>README.md</code> 说明用法与再生成方式。
选定方案后可以直接改 <code>scripts/make_icon.py</code> 以它重出 <code>resources/icon.png</code>。</div>
</div></body></html>
"""

out_dir = os.path.join(tempfile.gettempdir(), "logo-draft")
os.makedirs(out_dir, exist_ok=True)
out = os.path.join(out_dir, "preview.html")
with open(out, "w", encoding="utf-8") as f:
    f.write(HTML)
print("wrote", out)
