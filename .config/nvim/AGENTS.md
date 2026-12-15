# Neovim 的 Markdown 渲染维护说明

这份说明只涉及 Markdown 和 Telekasten。dotctl 将它随 Neovim 配置一起同步到本机。若在本机配置目录读到此文件，请回到 `dotfiles` 仓库，先阅读仓库根目录的 `AGENTS.md`，再修改仓库中的 `.config/nvim/`。从仓库根目录运行下方命令。已安装的 `render-markdown.nvim` 保持上游原样。

## 先确定要改哪一层

| 现象 | 入口 | 维护要点 |
| --- | --- | --- |
| 插件加载或换主题后样式丢失 | [lazy.lua](lua/config/lazy.lua)、[lazy-lock.json](lazy-lock.json) | Night Owl 默认启用，切回该主题时通过 `ColorSchemePre` 重新初始化。Quiet Light 用 `:colorscheme quietlight`。 |
| 颜色、粗斜体、复选框或代码块异常 | [markdown.lua](lua/config/markdown.lua) | `highlights` 定义高亮组，`options` 配置渲染。保留已选框的高亮链接和代码块整行背景，防止白底和 Qt 竖缝。代码围栏内的 Markdown 示例应保留原始标记。 |
| 原生与 VS Code 配色不同 | [markdown_theme.lua](lua/config/markdown_theme.lua) | Night Owl 保留专用色板，粗体为 `#c5e478`。其他主题从当前高亮组取色。交互式原生实例向 `stdpath("state")/markdown-palette.json` 发布 RGB，VS Code 后端每 500 ms 检查更新。无缓存时回退到 Night Owl。 |
| 章节编号、原生一级标题边线 | [markdown_heading_details.lua](lua/config/markdown_heading_details.lua) | Tree-sitter 统计 ATX 和 Setext 标题，`eol_right_align` 放置编号。计数需要包含视口之前的标题。 |
| 仅 VS Code 显示异常、折行、闪动 | [markdown_vscode.lua](lua/config/markdown_vscode.lua) | Lua 将高亮和虚拟文字映射到源文档的 UTF-16 范围。内嵌 JS 通过 `vscode.eval_async` 调用 VS Code 装饰 API。 |
| GUI 字体错误 | [init.lua](init.lua)、[ginit.vim](ginit.vim) | 共用 `vim.g.gui_font_size`，当前为 20。Neovide 字体列表只在末尾写一次字号，Qt 在 GUI 初始化后执行 `GuiFont`。 |

## 应保留的显示行为

- 对照 PowerShell 直接启动的 `nvim`、`nvim-qt.exe`、Neovide 和 VS Code 的 VSCode Neovim 扩展。普通模式阅读时隐藏标记，插入模式允许编辑当前行的源码。渲染不改原文。
- 一级标题的原生底线由 `edge()` 用独立的 `RenderMarkdownH1Border` 和 `hl_eol` 画在标题本行。保留左侧色块的完整行高，右侧 `§` 用 `combine` 延续底线。底线位置由字体和前端决定，软折行后每个视觉行都有下划线。VS Code 仍使用 `RenderMarkdownH1Bg.sp` 设置 CSS 边线颜色。
- 原生 H1 不占用相邻行，也不添加 `virt_lines`。源文档中的空行原样保留。Setext 隐藏标记行，底线附在最后一个标题文本行。
- 默认仅底线。可用 `nvim --cmd "lua vim.g.markdown_h1_overline=true" sample.md` 临时查看上下双线。四端共用此开关，若要持久启用，在 `init.lua` 加载 `config.lazy` 前设置该变量。

## VS Code 排障

- `markdownEdge(document)` 用当前文档的 `editor.wordWrap`、`wordWrapColumn` 和 `letterSpacing`。所有 Markdown 整行装饰（标题、围栏代码块、引用、分隔线）和章节编号共用右边界。列数模式还受当前分栏宽度限制。文档底色和行内标记单独处理。Lua 的 `prefetch_rows` 仅用于滚动预取。
- 引用底色只在 VS Code 中生成。按 Tree-sitter 的 `@markup.quote.markdown` 范围覆盖续行和提示块，嵌套引用只绘一次，标题和代码块优先。底色由当前主题的背景色和引用文字色混合得到。
- 本机 VS Code 用户设置的 `[markdown]` 使用 `editor.wordWrap = "bounded"`、`editor.wordWrapColumn = 80`、`editor.wrappingStrategy = "advanced"`。这些值由 VS Code 管理，未纳入 dotctl。换行列数可变。用 `Alt+Z` 临时切换时，配置 API 可能仍返回原值。
- 防闪动依赖两步。插件在解析后会先清空再显示，`on.clear` 应跳过这次中间清空，同时保留显式停用时的清理。JS 按编辑器缓存已发送的装饰，编辑时使受影响的范围失效。保留 VS Code 后端的 `debounce = 0`，并测试快速输入后立即按 Esc。
- 插件升级后检查 `render-markdown.request.context`、内置 handler 的标记结构和回调顺序。VS Code 升级后检查 Monaco 的 `.editor-scrollable` 和容器宽度计算。后端配置更新后可执行 `Neovim: Restart Extension`，若旧 JS 监听器仍驻留则重载测试窗口。

## 回归与部署

需要已安装的 Neovim 插件、Markdown 解析器和 Node.js。以下 PowerShell 命令临时加载仓库配置。主题测试会另开隔离状态目录的 Neovim 子进程。

```powershell
$oldConfig = $env:XDG_CONFIG_HOME
try {
    $env:XDG_CONFIG_HOME = (Resolve-Path .config).Path
    nvim --headless -n -i NONE -c "luafile .config/nvim/tests/markdown.lua"
    nvim --headless -n -i NONE -c "luafile .config/nvim/tests/markdown_vscode.lua"
    nvim --headless -u NONE -n -i NONE -l .config/nvim/tests/markdown_theme.lua
    node .config/nvim/tests/markdown_layout.cjs
} finally {
    $env:XDG_CONFIG_HOME = $oldConfig
}
```

分别确认原生网格、VS Code 装饰数据、主题同步和布局测试输出 `PASS`。JS 测试模拟扩展 API，像素位置还要看真实界面。

1. 在四端打开同一份样例。本机可用下载目录中的 `nvim-md-check-01a26f88.md`，第 28 行紧接下一级标题，第 177 行是「尾部验证」和 `§ 3`。该文件未入库，也可用仓库中 `.config/nvim/tests/markdown.lua` 的样例复现。
2. 检查中英文、emoji 后的加粗、转义符、代码块、复选框和表格。切换 `quietlight` 再切回 `night-owl`，检查 VS Code 调色板同步。
3. 在 VS Code 用宽窗口、窄分栏、非默认列数和长标题检查右边界。编辑一行并快速退出插入模式，确认其他行不闪动、章节编号及时更新，滚到文末仍能渲染。
4. 需要部署时按仓库根目录说明执行 `dotctl` 的 `plan nvim --json`、按已审阅 ID 应用、`verify nvim` 和再次检查计划。`check nvim` 是可选的启动诊断。用计划中的 `source` 和 `target` 确认仓库与本机目录。`tests/` 只保存在仓库。
