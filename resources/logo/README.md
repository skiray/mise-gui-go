# Logo 资源

`mise gui go` 的标识（MGG 主题）。矢量源优先，PNG 用于不方便内联 SVG 的场合。
应用图标 `resources/icon.png` 已采用连笔款（`scripts/make_icon.py` 生成）。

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

再生成：`gen/` 目录里是生成脚本——`gen_a.py` 参数化生成连笔路径，`gen_final.py`
导出全部 SVG/PNG（依赖本机 `segoesc.ttf`（Segoe Script）与 `Gabriola.ttf`，透明底
PNG 走 headless Edge），`build_preview.py` 出预览页。几何款直接手写坐标。
脚本里的 `DRAFT` 临时目录若已被系统清理，改到任意空目录即可。
