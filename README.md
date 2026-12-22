# Kero (kero-win)

本仓库是 [egoist/kero](https://github.com/egoist/kero) 的**自用魔改版本**，定位为一款轻量、纯粹的跨平台终端（重点面向 **Windows** 日常使用体验进行适配与定制）。

- **上游仓库（`Upstream`）**：`https://github.com/egoist/kero`
- **自用分支（`main`）**：在跟踪上游代码的基础上维护本地定制补丁，定期手动同步 `Upstream/main`
- **当前版本**：`2.1.36-patch.2026122210`（基于上游 `2.1.36` / commit `0ed22c5`）

详细改动明细、涉及文件与上游同步流程见 [修改台账（PATCHES.md）](PATCHES.md)。

## 已修改内容

### 1. 移除 AI / Coding Agent 相关功能（`3b36bed`）

将 Kero 精简为纯粹的会话式终端复用器，移除所有面向 Coding Agent 的耦合逻辑：

- **状态检测精简**：移除 `internal/detect`、`agents.toml` 与 OSC `9;4` 进度识别；当时窗格状态仅通过终端标题 Spinner 或程序主动写入的 OSC `7501` 上报判定（`kero report` 命令已随第 12 节移除），这套会话状态系统随后在第 14 节整体移除。
- **CLI 与插件清理**：移除 `kero skill`、`kero hook` 命令以及 Pi / OMP / OpenCode 相关集成插件和文档。
- **对话历史与恢复清理**：移除 Agent 对话持久化、`kero history`、`kero resume`、侧边栏 `Ended` / `Archived` 列表，恢复会话时直接重新启动 Shell（工作区设置了默认命令时例外，见第 11 节）。
- **变更对比精简**：移除 Changes 面板中的 Agent Turn 快照、`Last Turn` 基准、`Revert`/`Keep` 操作及 `kero diff --turn`。
- **界面与文案调整**：设置页将 `Agents` 调整为 `Command Line`（该页已在第 12 节随 CLI 一并移除），移除 `Resume agents` 与 `Session history` 等开关，移除 Agent 品牌图标、配色与多语言文案。

### 2. 分支治理、台账与版本规范

- **独立台账**：通过 [PATCHES.md](PATCHES.md) 登记所有本地魔改项及对应上游同步冲突处理建议。
- **版本与 Tag 约定**：见下文规则，`mygo.json` 中的 `"version"` 与 Release Tag 保持严格一致。

### 3. 恢复 1.x 风格项目侧边栏与顶部横向标签页（`c4c5218`）

参考上游 `1.x` 的界面布局，恢复“左侧边栏管理 Projects + 顶部横向标签页管理当前项目会话”的经典模式（默认关闭以保持 `2.x` 默认布局）：

- **设置与配置开关**：在 **Settings → General** 中新增 **Top session tabs / 顶部会话标签页** 开关，并对应配置文件键 `top-tabs = true`（支持设置搜索）。
- **左侧项目管理**：开启后侧边栏仅列出项目行，支持会话数显示、`Cmd/Ctrl+1..9` 快速切换项目、拖拽排序、右键菜单及记忆各项目上次打开的会话；空项目也会保持选中并提示新建会话。
- **顶部横向标签栏**：在主区域上方横向展示当前项目的会话标签（支持横向滚动、悬停关闭、鼠标中键关闭、双击重命名、`+` 新建会话、水平拖拽重排顺序、右键关闭其他/右侧会话，`Ctrl+Tab` 在当前项目标签内切换），并自动协调侧边栏折叠按钮与系统窗口控制按钮位置。

<img width="914" height="321" alt="图片" src="https://github.com/user-attachments/assets/9b70e51c-2180-4022-8a7f-02435ce60fef" />

### 4. 项目级右键默认 Shell 与默认命令（`c4c5218`）

在侧边栏项目右键菜单（标准模式与顶部标签页模式共用）中新增项目级启动配置，并随会话状态（`state.json`）持久化：

- **默认 Shell（Default Shell）子菜单**：通过 `host.shells` 与 `internal/shell` 自动探测本机可用终端（Windows 下支持 PowerShell 7 / `pwsh`、Windows PowerShell、命令提示符 `cmd`、已安装的 WSL 发行版如 `Ubuntu`、Git Bash；Unix 下列出系统可用 Shell），可通过 `project.shell` 为每个项目单独指定默认 Shell 或切回“自动（跟随系统默认）”。

  <img width="715" height="316" alt="图片" src="https://github.com/user-attachments/assets/cf4c37b4-9993-44e9-8675-b29ae85afa69" />
  
- **默认命令（Default Command…）**：通过 `project.command` 弹窗为指定项目设置创建新会话时自动执行的启动命令，并在项目 Tooltip 中展示当前配置。

  <img width="418" height="298" alt="图片" src="https://github.com/user-attachments/assets/5ba42b63-08ab-4f13-a406-5cdfb163a421" />

  <img width="736" height="376" alt="图片" src="https://github.com/user-attachments/assets/ada3a071-8766-491e-b0c6-b91e2f70131e" />

### 5. Windows 专项适配

> 后续针对 Windows 的终端行为、快捷键、窗口表现、ConPTY 等改进将陆续合入 `main`，并同步登记至 [PATCHES.md](PATCHES.md)。

### 6. 自用更新源与纯手动 Windows 发布工作流

- **独立更新源与签名校验**：将 [mygo.json](mygo.json) 中的 Release 仓库改为 `FlintyLemming/kero-win`，并替换为独立的 Ed25519 更新签名公钥（私钥通过 GitHub Actions Secret `MYGO_UPDATER_PRIVATE_KEY` 注入）。当时一并修改的服务端更新（`internal/update`）与安装脚本（`scripts/install-server.sh`、`scripts/install-server.ps1`）已随第 12 节删除。
- **纯手动 Windows 桌面端发布**：[.github/workflows/release.yml](.github/workflows/release.yml) 取消 `push: tags` 自动触发，仅保留 `workflow_dispatch` 手动触发；仅构建并校验 Windows 桌面端（`windows/amd64`、`windows/arm64`），移除 macOS / Linux 桌面端与 `kero-server` 打包签名任务，并将 `test` 任务限定为 `windows-latest`。[.github/workflows/ci.yml](.github/workflows/ci.yml) 将自动编译与测试限定为 `windows-latest`（仅执行 `go vet ./...`、`go test ./internal/...` 与 Windows `go build ./...`），移除跨平台 / `kero-server` 构建、安装脚本检查与自动调用 `server.yml` 的打包流程，并删除 `.github/workflows/server.yml`。同时修复 `internal/daemon` 与 `internal/git` 测试在 Windows 下的权限位、跨盘符路径、盘符前缀与符号链接兼容性。

### 7. 左上角加号改为“新建工作区（Workspace）”并支持无目录创建

- **新建工作区弹窗（`New Workspace…`）**：将侧边栏左上角 `+` 按钮（含展开侧边栏与标准模式下折叠侧边栏，对应新增动作 `project.new`、快捷键 `CmdOrCtrl+Shift+N` / `Ctrl+Shift+N`）从“新建会话”重定义为“新建工作区”，支持：
  - **仅填名称无目录创建**：只需输入名称即可创建工作区，无需绑定文件夹；
  - **可选文件夹**：可直接输入路径（支持本地 `~` 展开与校验），或通过`选择…`调用系统目录选择器，选定后在名称为空时自动回填目录名；
  - **默认 Shell 与默认命令**：支持在新建时直接选择默认 Shell 与默认启动命令，`project.create` 同步持久化 `Shell` 与 `Command`；
  - **创建后自动进入工作状态**：工作区创建完成后自动在其中启动一个初始会话并选中。
- **既有快捷入口保持不变**：左下角文件夹按钮保留为快捷“打开工作区（选目录）”，顶部标签页模式下标签栏右侧的 `+` 按钮保持为“在当前工作区新建会话”。
- **全局文案统一**：将菜单、弹窗、侧边栏、设置页与设置搜索中原本面向用户的 `Project / 项目 / プロジェクト` 统一为 `Workspace / 工作区 / ワークスペース`（保留 `project.open` 动作 ID 以兼容既有快捷键覆盖）。

### 8. 最大化 / 全屏时支持右上角盲点关闭窗口

- **主窗口与设置窗口角落关闭热区**：在自绘窗口控制按钮（Windows / Linux）处于最大化（`IsMaximized`）或全屏（`IsFullScreen`）状态时，将右上角关闭按钮（`close-window`）的交互热区无缝延伸至窗口最右上角边缘（`Top(0)`、`Right(0)`），移动鼠标到屏幕最右上角盲点即可直接高亮关闭按钮并点击关闭窗口，不再误触窗口拖拽或无响应。
- **视觉与普通窗口保持一致**：关闭按钮视觉上的圆角胶囊高亮与图标位置保持不变；还原为普通浮动窗口时自动恢复紧凑热区，不影响右上角拖拽与调整窗口大小。

### 9. 顶部标签栏右键 `+` 选择 Shell 新建标签页（不应用默认目录/命令）

- **右键菜单选择 Shell**：在顶部标签页（`top-tabs`）模式下，右键点击 Workspace 标签栏右侧的 `+` 新建标签页按钮，会弹出本机可用的 Shell 菜单（包含自动发现的 PowerShell / Command Prompt / Bash / WSL / macOS / Linux Shell 等，以及本地自定义 `Shell` 设置项）。
- **纯净启动，不应用默认文件夹与默认命令**：通过该菜单选择 Shell 新建标签页时，会显式跳过应用级默认目录设置（`NewSessionDir` / `NewSessionPath`）以及 Workspace 级默认文件夹（`Dir`）、默认命令（`Command`）和默认 Shell（`Shell`），直接以所选 Shell 在主目录中启动新会话；左键点击 `+` 仍按原有默认配置创建标签页。
- **与下拉菜单统一**：自第 15 节起，右键 `+` 弹出的是与 `⌄` 相同的新建标签页下拉菜单（在点击处显示，不再是系统原生菜单），选择 Shell 的行为不变。

### 10. 快捷键设置支持复制与粘贴（Copy / Paste）

- **Keyboard 设置页新增复制 / 粘贴配置项**：在 `internal/actions/actions.go` 的 `Edit` 分组中新增 `edit.copy`（复制，macOS 默认 `CmdOrCtrl+C`、Windows / Linux 默认 `Ctrl+Shift+C`）与 `edit.paste`（粘贴，macOS 默认 `CmdOrCtrl+V`、Windows / Linux 默认 `Ctrl+Shift+V`），支持在 **设置 → 快捷键**、设置搜索及配置文件 `keybind` 中自由修改、重置、解绑，并新增 `Insert` 键（含 `Shift+Insert`、`Ctrl+Insert`）的录制、显示与配置序列化支持。
- **全场景协同生效**：
  - **终端窗格与 Quick Terminal**：自定义复制/粘贴快捷键会同步写入 `terminal.Options.Keybinds`（`termKeybinds`）覆盖默认主快捷键并即时刷新菜单与终端上下文菜单显示，同时在 Windows 上保留仅选中文本时才复制、未选中时仍发送 SIGINT 的 `Ctrl+C` 降级行为；
  - **菜单栏与文本输入框**：Edit 菜单的 `RoleCopy` / `RolePaste` 自动跟随所配快捷键（解绑时不回落回系统默认键位，也不拦截正在录制中的快捷键输入）。

### 11. 恢复会话时重新执行工作区默认命令

- **重新打开后自动重跑默认命令**：Kero 重新打开（退出后再打开、开机后或更新后重启；第 13 节之前为 `kerod` 重启时）恢复会话时（**设置 → 打开 Kero 时恢复会话** / `restore-sessions = true`），按默认方式新建的会话会在显示历史与 `── restored · session ended … ──` 分隔线后，自动执行所属工作区**当前**的默认命令，无需再手动输入；修改过默认命令的，执行修改后的命令；默认命令已清空的，只启动 Shell。
- **哪些会话会重跑**：按默认方式新建的会话（左键 `+`、新建工作区时自动创建的初始会话等）都会跟随工作区默认命令，包括设置默认命令之前就已打开的会话。分屏出来的窗格、通过右键 `+` 选择 Shell 新建的标签页（不应用默认设置），以及旧版本用 `kero new -- 其他命令` 创建的自带命令会话，恢复时仍与之前一样只启动 Shell。
- **兼容旧状态**：旧版本 `kerod` 保存的会话没有记录是否跟随默认命令，此时若当初执行的命令与工作区当前默认命令一致，也会重新执行。

### 12. 移除服务端与远程主机、内置浏览器和命令行，改为纯本地终端

将 Kero 收敛为只在本机运行的终端，去掉所有“服务端 / 远程”的概念：

- **远程主机与服务端**：删除 **设置 → 主机（Hosts）** 页面及 `host`、`listen`、`listen-allow`、`remote-updates` 配置项；移除 SSH / WSL / tailnet 远程主机连接、`kerod` 的 Tailscale 监听、远程安装与更新、向远程窗格上传粘贴的图片与文件、远程目录选择器；删除 `cmd/kero-server`、`internal/remote`、`internal/tailscale`、`internal/service`、`internal/update` 以及服务端构建 / 安装脚本。侧边栏、顶部标签页与新建工作区弹窗不再出现主机名、主机颜色或主机选择。
- **内置浏览器**：删除浏览器窗格（`New Browser Pane` / `Open Location`）、广告拦截（`internal/adblock`）、**设置 → 浏览器** 页面及 `browser-block-ads`、`browser-filter-list` 配置项。旧版本保存的浏览器窗格在恢复时直接丢弃，只含浏览器窗格的会话随之移除。
- **命令行（`kero` CLI）**：删除 `kero` 命令及其全部子命令（`kero new`、`kero do`、`kero report`、`kero browser`、`kero config`、`kero daemon` 等）、**安装命令行工具…** 菜单项、**设置 → 命令行** 页面（含 Remote Control / `remote-control`）以及 `internal/cli`、`internal/clilink`；窗格环境不再注入 `KERO_SESSION`、`KERO_PANE`、`KERO_SOCKET`。（程序写入 OSC `7501` 上报自身状态的能力随后在第 14 节移除。）
- **本地会话引擎**：本节完成时会话仍运行在本机后台守护进程 `kerod` 中；`kerod` 随后在第 13 节中移除，会话改在 Kero 应用内运行。
- **兼容旧配置**：配置文件里已移除的键（`host`、`listen`、`listen-allow`、`remote-updates`、`remote-control`、`browser-block-ads`、`browser-filter-list`）读取时不再报错，并会在下次保存设置时自动清除。

### 13. 移除 `kerod` 后台服务，会话改在 Kero 应用内运行

不再单独运行 `kerod` 守护进程，会话随 Kero 一起启动和结束：

- **会话引擎内置**：原 `kerod` 的会话引擎（`internal/daemon`）改为在 Kero 进程内启动，应用与它之间通过内存连接通信，不再使用 Unix socket / Windows 命名管道；删除 `kerod` 的启动、后台分离与构建代码。
- **退出即结束会话**：退出 Kero 会结束各会话中运行的程序；工作区、会话与回滚历史会被保存，下次打开时（**设置 → 打开 Kero 时恢复会话** / `restore-sessions = true`，默认开启）在原文件夹中重新开始并显示历史，跟随默认命令的会话按第 11 节重跑默认命令。关闭该设置时只保留工作区，不恢复会话。
- **退出前确认**：通过菜单、托盘或快捷键退出，或在没有托盘图标时关闭最后一个窗口时，若仍有会话中运行着 Shell 以外的程序，会先询问是否退出（受 **设置 → 关闭正在运行的程序前询问** / `confirm-close` 控制）。系统注销 / 关机以及更新器的“重新启动”不会询问。
- **退出并结束所有会话…**：保留该菜单项，含义改为彻底结束全部会话，下次打开 Kero 时也不再恢复。
- **从旧版本升级**：新版本首次启动时，会先让仍在运行的旧版 `kerod` 保存状态并退出，再接管并恢复其会话。两者共用 `kerod.lock`，不会同时运行；若已有另一个 Kero 在运行同一数据目录中的会话，会提示先退出它再重试。
- **界面清理**：删除 **设置 → 高级 → 后台服务** 分组、底栏的“重启后台服务”提示、命令面板中的 **Restart Background Service** 与更新后重启 `kerod` 的提示；日志改为数据目录下的 `kero.log`，可在 **设置 → 高级 → 数据 → 日志** 中打开所在位置。
- **文档**：同步更新中、英、日文档（首页、快速开始、会话、快捷键、状态、配置）、Bug 反馈模板与 `RELEASING.md`。

### 14. 移除会话状态与 AI Agent 联动残留

第 1 节移除 Coding Agent 专属功能后，仍保留着一套为 Agent 工作流设计的“会话状态”系统（运行中 / 等待你 / 出错 / 完成未查看），它的作用就是盯着 Agent 干活。本节将其连同相关联动整体移除，Kero 不再判断窗格“在忙什么”：

- **状态图标与对勾**：侧边栏会话行、顶部标签页、工作区行（`top-tabs`）、窗格标题栏、分屏窗格列表与命令面板不再显示转圈 / 进度环、等待你的琥珀色圆环、出错标记，以及“完成未查看”的实心对勾和空闲时的灰色对勾；只有 Shell 已退出的会话 / 窗格仍显示淡色的圆圈叉号，标题栏保留“已退出 {code}”与“重新启动”。会话名不再因未读加粗，侧边栏会话行不再显示状态持续时长（按住 `Cmd` / `Ctrl` 时仍显示 `1..9` 快捷键），详细行的第二行只显示分支与改动（没有时显示文件夹）。
- **状态判定与协议**：会话引擎不再通过标题 Spinner 判断“运行中”，不再解析 OSC `7501`（Program Status Protocol）上报及其查询应答，也不再记录“已查看 / 未读”；`proto.Status` 只剩 `idle` / `exited`，删除 `Pane` 的 `Unread`、`Message`、`Kind`、`Progress`、`Records`、`Since` 以及 `State.Viewed`。仍解析 OSC `133;D`（第 11 节重跑默认命令所需）。Git 状态统一每 30 秒刷新（原先运行中为 4 秒），右侧 Changes / Files 不再在运行中每隔几秒重新读取，仍随 Git 状态变化及切换会话时更新。
- **通知与 Dock**：删除“会话需要你 / 程序完成 / 程序失败”通知与 Dock 角标、弹跳（`notify-on-waiting`、`notify-on-done`、`notify-on-error`、`dock-badge`、`dock-bounce`）。程序自己发出的桌面通知（OSC 9 / 777 / 99）照常显示，**设置 → 通知** 只保留 **播放声音**（`notify-sound`）与 **发送测试通知**。
- **跳转与计数**：删除 **跳到需要你的会话**（`session.attention`，`Cmd+J` / `Ctrl+Shift+J`）、侧边栏底部的“需要你 / 运行中 / 完成未查看”计数、项目头部的“N 个需要你”，以及会话右键菜单的 **标记为已读**。
- **会话命名与保持唤醒**：`session-name` 去掉 `lead`（需要你的窗格），只剩 `focused` / `folder`；**保持电脑唤醒** 去掉“工作时”，只剩“关闭 / 始终”（`keep-computer-awake = off` / `on`）。
- **兼容旧配置**：配置文件里的上述已删除键，以及第 1 节遗留的 `resume-agents`、`session-history`，读取时不再报错，并在下次保存设置时清除；`session-name = lead` 读作 `focused`，`keep-computer-awake = working` / `agents` 读作 `off`；绑定到 `session.attention`、`conversation.resume` 的 `keybind` 会被忽略。
- **文档**：中、英、日文档的“状态与通知”页改为“通知”页，并同步首页、快速开始、会话、窗格、Changes、快捷键与配置页，删除其中残留的 Agent 相关描述（对话恢复与历史、`Last Turn`、`Revert` / `Keep` 等）。

### 15. 顶部标签栏新建按钮改为 Windows Terminal 风格的拆分按钮与下拉菜单

- **拆分按钮 `+ | ⌄`**：顶部标签页（`top-tabs`）模式下，标签栏右侧的新建按钮改为 Windows Terminal 式的拆分按钮：左侧 `+` 与原来一样按默认配置新建会话；悬停或菜单打开时两半共用圆角底色、中间显示分隔线。
- **下拉菜单**：点击 `⌄` 在按钮下方（与 `+` 左对齐）弹出 Kero 自绘的菜单，样式参照 Windows Terminal：
  - 先列出本机可用的 Shell（与右键菜单相同：PowerShell、Windows PowerShell、命令提示符、各 WSL 发行版、Git Bash，以及不在其中的自定义 `Shell` 设置项），每项左侧带 Shell 图标、右侧显示快捷键；当前工作区按 `+` 会启动的那个 Shell（工作区默认 Shell → 设置中的 Shell → 系统登录 Shell）以粗体显示。选择后与右键菜单一样以所选 Shell 新建标签页，不应用默认文件夹与默认命令。
  - 分隔线后为 **设置**（`Ctrl+,`）、**命令面板**（`Ctrl+Shift+P`，即 **前往会话…** 面板）与 **关于**（打开 **设置 → 通用** 并滚动到 **版本** / 检查更新）。
  - 支持键盘操作：方向键移动、`Enter` 选择、`Esc` 关闭、输入首字母跳转；悬停或键盘选中项显示浅色底。
- **Shell 图标**：为 Kero 自绘的彩色圆角图块（非各产品官方标志），按类型区分颜色：PowerShell 与命令提示符为 `>_`（命令提示符带窗口标题栏），WSL 发行版、Git Bash 与 macOS / Linux Shell 为 `$`；WSL 发行版按名称（Ubuntu、Debian、Kali、openSUSE、Arch、Fedora、Alpine、Oracle）取不同颜色，其余为青绿色。
- **`Ctrl+Shift+1` … `Ctrl+Shift+9`**：与 Windows Terminal 一样，按下拉菜单中的顺序以第 1–9 个 Shell 新建标签页（行为同在菜单中选择）；侧边栏模式下同样可用，在当前会话所在工作区新建。这些组合键由窗口优先处理，不再传给终端中的程序。

### 16. 同步上游 v2.1.36（仅终端相关）

合并上游 `v2.1.36`，只合入与终端本身相关的改动；涉及已删除功能（AI Agent、远程主机、Dock 角标等）的上游改动不合入：

- **已合入**：
  - **`font-zoom`**：配置文件中设为 `font-zoom = false` 后，`Ctrl` + 滚轮、`Ctrl+=` / `Ctrl+-` / `Ctrl+0` 与菜单中的放大 / 缩小 / 实际大小不再改变字号（默认 `true`）。
  - **Files 标签行右键菜单**：新增 **在文件资源管理器中显示**、**复制路径**、**复制相对路径** 与 **在窗格中插入路径**。最后一项在上游名为“发送给智能体”，本分支改为中性名称，行为不变：与把该行拖到窗格上一样，输入按窗格 Shell 转义的路径，不按回车。
  - **MyGo 升级**：`Ctrl` + 点击折到下一行的链接时打开完整链接。
  - **内存优化**：会话输出帧的读写复用缓冲区、控制消息只解析一次，持续输出时分配更少内存；设置环境变量 `KERO_HEAP_PROFILE=1` 后，Kero 退出时在临时目录写出 `heap-<pid>.pprof` 与 `heap-<pid>.stats`，用于排查内存占用。
- **未合入**：CodeBuddy Code / PiG Agent 支持、Dock 角标计数模式（`dock-badge`）、远程主机安装前的 glibc 版本检查。

### 17. Windows 下新建标签页 / 窗格自动加载最新系统与用户环境变量

- **无需重启 Kero 即可生效**：在 Windows 上通过 `winget` 安装 CLI 工具或在系统设置中修改 / 删除环境变量（含 `PATH`）后，直接新建标签页（PowerShell 7 / Windows PowerShell / 命令提示符 / Git Bash / WSL）、分屏、打开 Quick Terminal 或重启窗格即可立即获得最新的系统、用户与易失环境变量，无需先彻底退出托盘中的 Kero 进程再重启。
- **行为与细节**：每次启动窗格时通过 Win32 `CreateEnvironmentBlock(token, false)`（以 `TOKEN_QUERY | TOKEN_DUPLICATE` 显式打开当前进程令牌，异常或空块时回退到 `os.Environ()`）重建当前用户的最新环境块，再按优先级叠加 Kero 终端变量、配置 `env` 与窗格附加变量；同时修复 Windows 下大小写不敏感的环境键过滤（含 `WT_SESSION` / `WT_PROFILE_ID`）与 `LANG` / `LC_ALL` / `LC_CTYPE` 判定，按 `CreateProcessW` 要求对环境块排序，并优先依据子进程最新 `PATH` / `PATHEXT` 解析裸可执行文件名。

### 18. 命令窗格原地重连与重跑工作区默认命令

在 Windows 下，带默认命令（如 `ssh xxx`）的工作区通过 PowerShell `-NoExit` 启动；连接断开或命令结束后，窗格会停留在本地 PowerShell 提示符（`PS>`）。本次改动支持在不新开标签页的前提下原地重连并重跑工作区默认命令，同时修复窗格重启行为：

- **原地重连 / 重跑**：当窗格启动命令（或工作区默认命令）已经结束、回落到本地 Shell 提示符且没有前台程序运行时，可在当前窗格内重新执行命令：保留原有回滚缓冲与终端会话，不新开标签页；重连前写入安全终端复位与分隔提示，并隔离旧进程退出与残留输出，避免串入新会话。使用 OSC `133;D` 上报命令退出的 Shell（PowerShell / Windows PowerShell / POSIX / Git Bash）依据退出标记判定；`cmd` 在启动命令短暂宽限（1 秒）且无前台子进程后允许重连；WSL 因无法观测虚拟机内的前台进程不支持存活原地重连（已退出窗格仍可正常重启）。
- **修复 `pane.restart`（`Ctrl+Shift+R` / macOS `⌘⇧R`）**：通过快捷键、Session 菜单、右键菜单、命令面板或窗格标题栏按钮重启窗格时：
  - 已退出窗格不再只启动纯 Shell：跟随工作区默认命令的窗格会重跑所属工作区**当前**的默认命令（修改默认命令后立即生效；默认命令已清空时只启动 Shell，不回退到旧命令），其他带启动命令的窗格重跑其原启动命令；
  - 存活在本地回退提示符的窗格在安全条件（启动命令已结束且无前台程序运行）下直接原地重连并重跑；若仍有前台程序运行则返回明确错误并以 toast 提示，不终止该程序；
  - 修复启动失败时提前篡改窗格状态的问题，仅在成功启动新进程后更新状态。
- **界面入口**：
  - 默认命令退出回到本地 Shell 且可安全重连时，终端底部居中浮出提示条：“连接已断开”（`ssh`）或“命令已退出”，附“重新运行 <命令>”按钮（带 `pane.restart` 快捷键）与忽略按钮；忽略后同一 Shell 内不再出现。窗格标题栏同时显示状态标签，悬停提示显示将要重跑的命令；
  - 会话/标签页右键菜单、拆分窗格行右键菜单与命令面板均提供对应入口（命令面板与菜单项在可重连时显示为“重连窗格”/“重连”，已退出时为“重启”）；原有 `Ctrl+Shift+R`（`pane.restart`）在同一状态下直接生效。
- **范围说明**：不包含 PSReadLine 按窗格历史隔离（Plan B，另行规划）。


为了在定期同步上游的同时清晰标识每次自用构建，并兼容 `mygo` 与 `.github/workflows/release.yml` 的格式校验，版本与 Tag 统一采用：

- **版本号（`mygo.json`）**：`<上游版本>-patch.<YYYYMMDDHH>`
  - 示例：`2.1.35-patch.2026111518`
- **Git Tag**：`v<上游版本>-patch.<YYYYMMDDHH>`
  - 示例：`v2.1.35-patch.2026111518`

## 常用维护命令

```sh
# 拉取上游最新代码
git fetch Upstream

# 合并上游 main 到本地 main（定期手动同步）
git merge Upstream/main

# 运行测试（Windows/全平台 internal 包）
go test ./internal/...
```

## 原版功能与许可

保留上游 Kero 的核心终端能力（会话保存与恢复、基于 libghostty 的终端渲染）；上游的 `kero` CLI、SSH/WSL 远程主机与内置浏览器已移除（见第 12 节），`kerod` 后台守护进程改为在应用内运行（见第 13 节）。

原版文档见 [docs/index.md](docs/index.md)。本项目遵循 [LICENSE](LICENSE)（MIT）。
