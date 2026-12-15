# testdata：真机抓的 mise 输出

解析器测试只允许用这里的文件，禁止手写"想象中的 JSON"（规格书 §4.5）。

## 这些文件怎么来的

2026-12-12 在 Windows 11、mise 2026.12.6 上抓取（用户目录路径已脱敏）：

```powershell
cd $env:USERPROFILE
mise ls --json                      > testdata/ls.json
mise ls --global --json             > testdata/ls-global.json
mise outdated --inactive --json     > testdata/outdated.json
mise ls java --json                 > testdata/ls-java.json
mise ls-remote java --json          > testdata/ls-remote-java.json

# 一个真实项目：mise.toml 里 java = "21"、node = "22"，但本机没有安装
cd <含 mise.toml 的临时项目目录>
mise ls --project --json            > testdata/ls-project.json
```

## 抓取时的机器状态

- 装 mise 之前本机没有任何 mise 管理的工具，所以 `ls.json` / `ls-global.json` /
  `ls-java.json` / `outdated.json` 都是 `{}` 或空数组——**这是真实输出，不是占位符**。
- `ls-project.json` 是当前信息量最大的夹具：它包含 `requested_version`、`source`、
  `installed: false`，正是用户首次打开一个已有项目时的样子。
- `ls-remote-java.json` 是完整的远端版本表（320 KB），用来测 `ls-remote` 解析。

## 什么时候重新抓

以下任一情况发生后重跑上面的命令，把旧文件覆盖：

- 本机用 mise 装/卸了任何工具（`ls.json` 才会有 `installed: true` 的记录）；
- mise 升级（`mise --version` 变了）；
- 换机器做验收。

`internal/mise/*_test.go` 里的测试会在夹具缺失时直接失败，空夹具处会 `t.Skip` 并说明原因。

夹具里的用户目录统一写成 `user`，仅用于示例，不对应任何真实机器。
