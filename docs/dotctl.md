# dotctl 使用指南

在 dotfiles 仓库里维护配置，通过 dotctl 预览和应用。程序将配置复制为独立文件，不会自动提交、推送、安装插件或后台同步。先在可信的仓库运行，Neovim 检查会执行其中的 Lua 配置。

## 第一次用

将对应系统、架构的可执行文件放到仓库根目录，重命名为 Windows 的 `dotctl.exe` 或 macOS、Linux 的 `dotctl`。Unix 上先执行 `chmod +x ./dotctl`。也可以用 Go 1.25+ 从源码编译。

| | Windows PowerShell | macOS / Linux |
|---|---|---|
| 从源码构建 | `$env:CGO_ENABLED="0"; go build -trimpath ./cmd/dotctl` | `CGO_ENABLED=0 go build -trimpath ./cmd/dotctl` |
| 打开界面 | `.\dotctl.exe` | `./dotctl` |
| 查看概况 | `.\dotctl.exe status` | `./dotctl status` |

下面用 `dotctl` 简写。程序从当前目录向上寻找 dotfiles.yaml，也会检查可执行文件所在目录及上级。可以设置 `DOTCTL_CONFIG` 指定清单。非交互终端默认只显示概况。

1. 按 **j / k** 向下或向上选择应用，核对顶部的真实目标路径。按 **l** 进入文件列表，再按 **l** 查看差异。按 **h** 逐层返回。方向键和 Tab 仍可用。
2. 选中文件，按 **d** 查看本机到仓库的差异。减号表示本机内容，加号表示仓库内容。Esc 返回。
3. 有冲突时按 **K**（Shift + k）保留本机，或 **o** 选用仓库。选择保存在本机，退出界面后仍有效，尚未写入应用。应用前可重新选择。如果两个版本都有需要保留的改动，先退出并手动合并，再刷新。
4. 按 **a** 复核整个应用，注意删除数量。按 **y** 执行，**n** 取消。**r** 重新扫描文件，**q** 退出。修改了 YAML 后重启工具。

### Vim 快捷键

| 按键 | 操作 |
|---|---|
| `j` / `k` | 下移 / 上移，支持 `5j`、`3k` 等数字前缀 |
| `h` / `l` | 返回上一级 / 进入下一级（应用 → 文件 → 差异） |
| `gg` / `G` | 跳到开头 / 末尾，`12G` 跳到第 12 项 |
| `Ctrl+d` / `Ctrl+u` | 向下 / 向上翻半页 |
| `Ctrl+f` / `Ctrl+b` | 向下 / 向上翻整页 |
| `/` 输入文字再按 Enter | 搜索当前列表或差异，不区分大小写，Esc 取消 |
| `n` / `N` | 下一处 / 上一处匹配。确认应用时 `n` 表示取消 |

同名同内容的文件只会登记基线，文本仅 CRLF / LF 不同也不会重写。已有内容不同时默认阻断整个应用。只存在于本机的未受管文件保留。只删除曾经受管、内容未变、仍在清单匹配范围内且源文件已删除的文件，或明确选择采用仓库删除结果的冲突文件。整个应用没有匹配源文件时拒绝执行。取消某个匹配规则不会清理原来的本机文件。

## 常用命令

```sh
dotctl status
dotctl plan nvim
dotctl diff nvim lazy-lock.json
dotctl check nvim
dotctl apply nvim
dotctl verify nvim
dotctl rollback nvim
```

- `status` 的 ready 表示有待确认操作，可能只是首次登记。blocked 表示需要处理冲突。查看文件清单用 `plan`，路径以应用源目录为基准。
- 例子：若要保留本机已有插件版本，执行 `dotctl resolve nvim lazy-lock.json --keep`，再运行 `dotctl apply nvim`。改选仓库版本用 `--repo`。两者按完整文件选择，不会自动合并键。任意一侧内容变化后，旧选择不会静默覆盖新内容。
- `check` 检查仓库源。Neovim 会用临时配置目录启动无界面进程并复用现有插件，超时 25 秒。需要本机已安装 nvim 和所需插件。检查隔离配置目录，不是安全沙箱。其他应用目前检查路径、规则和可读性，未实现各软件专属语法测试。
- `apply` 在写入前检查实际候选，写入后核对文件和应用检查。它会先保存备份。失败时尝试撤销，发生中断或恢复失败时按提示运行 `rollback`。此命令会列出最新一批的路径并请求确认。每次选择、部署或回收都是独立批次。如果目标之后被编辑，工具拒绝用旧备份覆盖。
- `capture nvim init.lua` 预览将已有的本机文件写回仓库。先用 `diff` 检查内容，确认后追加 `--write 返回的ID`。它只处理指定文件，不新增未登记文件，不会删除仓库文件。已经跟踪且仓库也发生变化时需要手动合并。
- 自动执行可以读取 `dotctl plan nvim --json`。只在明确核对路径、改动及删除项并且 blocked 为 false 时执行 `dotctl apply nvim --plan 计划ID`，这会跳过交互确认。退出码 0 成功，1 普通错误或取消，2 冲突，3 计划过期。JSON 仅输出元数据，diff 会直接打印内容。

## YAML 清单

编辑 [dotfiles.yaml](../dotfiles.yaml)，无需重新编译。单文件直接写两个文件路径，目录规则需要 include。

```yaml
apps:
  vim:
    source: .vimrc
    target: ~/.vimrc
    windows:
      target: ~/_vimrc

  nvim:
    source: .config/nvim
    target: ${NVIM_CONFIG}
    include: [AGENTS.md, init.lua, ginit.vim, lazy-lock.json, "lua/config/*.lua"]
    check: nvim
```

- source 相对于 YAML 文件。路径统一用 /，星号只匹配一层，不支持双星。只纳入普通文件，避免链接、历史记录、自动备份、秘密、软件安装树和应用缓存。单文件上限 16 MiB。
- 默认所有平台启用。用 `platforms: [linux, darwin]` 限制平台，可用 windows、linux、darwin 节点覆盖目标。Windows 的 powershell 对应 Windows PowerShell 5.1。
- `${NVIM_CONFIG}` 尊重 XDG_CONFIG_HOME 和 NVIM_APPNAME。用 `DOTCTL_TARGET_NVIM` 指定某台机器的实际配置目录。其他应用类推，名称大写，连字符换下划线。单文件规则需要覆盖到完整文件名。
- 状态目录默认 `~/.dotctl/state`，可通过绝对路径变量 `DOTCTL_HOME` 覆盖其上级。各应用按源路径和目标映射分开记录。更换路径后按首次接管处理。备份含原始字节，未加密，不要放进 Git 或共享目录。默认保留历史，回滚不会清理空目录，不保证恢复扩展 ACL 或文件属性。
- 仍可查看 [旧脚本说明](../README.md)，请避免同时用旧 Python 脚本和 dotctl 部署同一个应用。

## 开发检查

```sh
go test -trimpath ./...
go vet -trimpath ./...
```

测试使用临时目录。不要将个人目录设为测试目标。Linux 发行版构建使用 `CGO_ENABLED=0`，amd64 使用 `GOAMD64=v1`。跨平台编译成功后仍要在目标系统测试。