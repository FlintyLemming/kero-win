# 魔改台账（Modification Ledger）

本文件用于记录 `kero-win`（`origin/main`）相对上游 [egoist/kero](https://github.com/egoist/kero)（`Upstream/main`）的所有本地修改，以便定期手动同步上游代码时快速定位差异、解决冲突和追踪回归。

## 仓库与版本基线

| 项目 | 值 |
| --- | --- |
| 上游 Remote | `Upstream` (`https://github.com/egoist/kero.git`) |
| 下游 Remote | `origin` (`git@github.com:FlintyLemming/kero-win.git`) |
| 工作分支 | `main` |
| 当前上游同步基线 | `0ed22c528f4ac729e584a66a471f13862767eebc`（上游 `v2.1.36`，见 P016） |
| 当前版本 / Tag | `2.1.36-patch.2026122210` / `v2.1.36-patch.2026122210` |

## 版本号与 Tag 规则

- **格式**：
  - `mygo.json` `"version"`：`<upstream_version>-patch.<YYYYMMDDHH>`
  - Git Tag：`v<upstream_version>-patch.<YYYYMMDDHH>`
- **命名说明**：
  - `<upstream_version>` 取当前已同步的上游 `mygo.json` 版本号（如 `2.1.35`）。
  - `<YYYYMMDDHH>` 取打包/发布时的本地日期与小时（24 小时制，如 `2026111518`）。
- **兼容性**：
  - 符合 SemVer 2.0.0 预发布格式；
  - 满足 `.github/workflows/release.yml` 的 `v$(jq -r .version mygo.json)` 校验；
  - 满足 `mygo` Windows 资源版本解析（在 `-` 处截断主版本号）。

---

## 修改台账总览

| ID | 状态 | 日期 | 提交 | 类别 | 摘要 |
| --- | --- | --- | --- | --- | --- |
| P001 | 已应用 | 2026-11-13 | `3b36bed` | 功能精简 | 移除全部 AI / Coding Agent 功能，还原为通用终端 |
| P002 | 已应用 | 2026-11-15 | `ee669f1` | 仓库治理 | 配置 `Upstream`、更新 `README.md`、建立台账 `PATCHES.md`、设定 `patch` 版本规则 |
| P003 | 已应用 | 2026-11-15 | `c4c5218` | UI 与项目配置 | 恢复 1.x 风格项目侧边栏 + 顶部横向标签页（`top-tabs`），新增项目级默认 Shell 与默认命令 |
| P004 | 已应用 | 2026-11-15 | `b057a97` | UI 与交互 | 为顶部会话标签页增加鼠标中键关闭功能 |
| P005 | 已应用 | 2026-11-15 | `ee6979f` | 更新源与 CI/CD | 更新源与公钥切换到 `FlintyLemming/kero-win`；发布改为纯手动 Windows 桌面端；CI/测试限定 Windows 并修复 Windows 测试兼容性 |
| P006 | 已应用 | 2026-11-15 | `e775b2f` | UI 与工作区管理 | 左上角 `+` 改为新建工作区弹窗（支持无目录创建、Shell/命令预配置），全量统一 Workspace 术语 |
| P007 | 已应用 | 2026-11-15 | `7cccddc` | Windows UI 与交互 | 最大化或全屏时将主窗口与设置窗口关闭按钮热区延伸至最右上角盲点 |
| P008 | 已应用 | 2026-11-15 | `7cccddc` | UI 与会话创建 | Workspace 顶部标签栏右键 `+` 支持选择 Shell 新建标签页，且不应用默认文件夹与默认命令 |
| P009 | 已应用 | 2026-11-15 | `bf7369e` | 快捷键与设置 | 在快捷键设置、配置文件、Edit 菜单与终端中新增可自定义/解绑的复制（`edit.copy`）与粘贴（`edit.paste`）快捷键（含 `Insert` 键录制） |
| P010 | 已应用 | 2026-11-15 | `d500561`、`bb30f45` | Windows 测试与发布 | 修复 `windows-latest` Runner 下 `TestSaveKeepsASymlinkedConfig` 与 `TestConsoleInheritCursor/system` 兼容性，并补充 `CHANGELOG.md` 发版说明 |
| P011 | 已应用 | 2026-12-04 | `4930c1d` | 会话恢复 | 恢复会话时（`kerod` 重启，P013 起为 Kero 启动），跟随工作区默认命令的会话重新执行工作区当前的默认命令 |
| P012 | 已应用 | 2026-12-04 | `43815a0` | 功能精简 | 移除服务端 / 远程主机（`kero-server`、tailnet 监听、远程安装与更新）、内置浏览器与 `kero` CLI，改为纯本地终端（本机 `kerod` 随后由 P013 移除） |
| P013 | 已应用 | 2026-12-04 | `43815a0` | 功能精简 | 移除 `kerod` 后台守护进程：会话引擎改在应用内运行，退出 Kero 即结束会话、下次启动时恢复；有程序运行时退出前确认；删除后台服务设置与重启入口 |
| P014 | 已应用 | 2026-12-04 | `6149fe9` | 功能精简 | 移除会话状态系统（运行中 / 等待你 / 出错 / 完成未查看、标题 Spinner 与 OSC `7501` 判定、状态通知与 Dock 角标、`session.attention`、各处状态图标与对勾），只保留 Shell 退出标记；兼容旧配置并清理残留的 Agent 文档 |
| P015 | 已应用 | 2026-12-04 | `e0d3c0a` | UI 与会话创建 | 顶部标签栏新建按钮改为 Windows Terminal 式拆分按钮 `+ \| ⌄`：下拉菜单列出带图标与 `Ctrl+Shift+1..9` 的 Shell（默认 Shell 加粗）及设置 / 命令面板 / 关于；右键 `+` 改为同一菜单；新增 `Ctrl+Shift+1..9` 按序新建 Shell 标签页 |
| P016 | 已应用 | 2026-12-04 | `4b84f22` | 上游同步 | 合并上游 `v2.1.36`（`09eb1d4..0ed22c5`），只取终端相关改动：MyGo 升级、`font-zoom`、Files 行菜单（上游“发送给智能体”改为“在窗格中插入路径”）、帧读写内存优化与 `KERO_HEAP_PROFILE`；不合入 CodeBuddy / PiG、Dock 角标模式与远程主机 glibc 检查；版本升至 `2.1.36-patch.2026120421` |
| P017 | 已应用 | 2026-12-07 | `e10719a` | Windows 环境适配 | Windows 下新建标签页 / 分屏 / Quick Terminal / 重启或恢复窗格时通过 `CreateEnvironmentBlock` 实时读取最新系统与用户环境变量（无需彻底退出重启 Kero），修复大小写不敏感过滤与 `LANG` 判定，规范环境块排序，并优先按子进程最新 `PATH` 解析裸可执行文件名 |
| P018 | 已应用 | 2026-12-22 | `5effc17` | 交互与会话恢复 | 支持命令窗格在本地回退提示符原地重连/重跑工作区默认命令（保留回滚缓冲、不新开标签页），修复 `pane.restart` 重跑当前默认命令，并在终端底部提示条、右键菜单与命令面板提供重连入口（不含 PSReadLine 历史隔离） |

---

## 修改明细

### P001：移除全部 AI / Coding Agent 功能

- **Commit**：`3b36bed` (`Remove the AI features`)
- **目的**：去掉 Coding Agent 专属逻辑，仅保留纯净的会话终端、守护进程持久化、CLI 与远程主机能力。
- **改动清单**：
  1. **状态检测与协议**：
     - 删除 `internal/detect/`（含所有 `manifests/*.toml` 与测试）以及 `agents.toml` 支持；
     - 删除 OSC `9;4` 进度识别，仅保留标题 Spinner 与 `kero report`（OSC `7501`）；二者随后分别由 P012（`kero report`）与 P014（标题 Spinner、OSC `7501` 及整个会话状态系统）移除。
  2. **CLI 与 Agent 插件**：
     - 删除 `internal/cli/skill.go`、`internal/cli/skill_test.go`、`internal/cli/hook.go`、`internal/cli/hook_test.go`、`internal/cli/hook_windows_test.go`；
     - 删除 `internal/cli/agents/`（Pi / OMP / OpenCode 插件）；
     - 精简 `internal/cli/cli.go`、`internal/cli/config.go`、`internal/cli/events.go`、`internal/cli/remote.go` 中的 Agent 命令与文案。
  3. **会话历史与恢复**：
     - 删除 `internal/daemon/conversations.go`、`internal/daemon/conversations_test.go`、`ended.go`；
     - 精简 `internal/daemon/session.go`、`sessions.go`、`store.go`、`rpc.go`、`git.go`、`internal/proto/proto.go`，移除对话记录与恢复逻辑，侧边栏不再显示 `Ended`/`Archived`；
     - 恢复会话时直接启动默认 Shell。
  4. **Changes / Diff 精简**：
     - 精简 `internal/git/diff.go`、`internal/git/git.go`、`view.go` 等，移除 Agent Turn 快照、`Last Turn`、`Revert`/`Keep`、`kero diff --turn`。
  5. **UI、设置、图标与本地化**：
     - 调整 `app.go`、`side.go`、`palette.go`、`settings_view.go`、`settings_search.go`、`awake.go`、`icons.go` 等：Settings 中 `Agents` 改为 `Command Line`，移除 `Resume agents` / `Session history`；
     - 删除 `icons/si-*.svg` 与 `icons/f7-arrow-uturn-left.svg`；
     - 删除 `docs/agents.md`、`docs/ja/agents.md`、`docs/zh/agents.md` 并更新 `docs/sidebar.json`、`README.md`；
     - 更新 `locales/en.json`、`locales/ja.json`、`locales/zh-Hans.json` 及 `locales/catalog_gen.go`。
- **同步上游时的冲突处理原则**：
  - 若上游修改了上述已删除目录/文件（如 `internal/detect/**`、`internal/cli/hook*`、`internal/cli/skill*`、`internal/daemon/conversations*`、`ended.go`、`docs/*/agents.md`），保持删除状态（`git rm`）。
  - 若上游在 `side.go`、`settings_view.go`、`internal/daemon/session.go`、`internal/cli/cli.go`、`locales/*.json` 等共享文件中新增或调整了非 AI 功能，保留上游新功能并剔除其中引用已删 Agent 模块的代码；如涉及翻译生成，同步检查 `locales/catalog_gen.go`。

### P002：仓库治理与版本规范

- **日期**：2026-11-15
- **改动清单**：
  - 添加上游远程仓库 `Upstream` -> `https://github.com/egoist/kero.git`；
  - 重写 [README.md](README.md)，说明仓库用途、已改动点与版本规则；
  - 新增本台账 [PATCHES.md](PATCHES.md)；
  - 更新 [mygo.json](mygo.json) 的 `"version"` 为 `2.1.35-patch.2026111518`。

### P003：1.x 风格顶部会话标签页、项目默认 Shell 与默认命令

- **Commit**：`c4c5218` (`Feat: add top session tabs, project default command, and project default shell`)
- **日期**：2026-11-15
- **目的**：找回上游 `1.x` 左侧项目导航 + 顶部横向标签页布局（可通过设置切换），并支持在项目右键菜单中为不同项目独立指定默认 Shell 与默认启动命令。
- **改动清单**：
  1. **设置与本地化**：
     - 在 `internal/settings/settings.go` 与 `internal/settings/config.go` 新增 `TopTabs bool`（配置项 `top-tabs`，默认 `false`），并在 `internal/settings/config_test.go` 增加配置往返测试；
     - 在 `settings_view.go`（General 页）和 `settings_search.go` 暴露 **Top session tabs / 顶部会话标签页** 开关与检索关键词；
     - 在 `locales/en.json`、`locales/ja.json`、`locales/zh-Hans.json` 增加对应词条并重新生成 `locales/catalog_gen.go`。
  2. **项目切换、标签排序与快捷键**：
     - 在 `app.go`、`hosts.go`、`palette.go` 维护当前选中项目（`selectedProject`）与各项目上次会话记忆（`projectSession`），支持 `Cmd/Ctrl+1..9` 切换项目、`Ctrl+Tab` / 上下一会话在当前项目标签内切换，以及关闭最后一个会话时留在空项目。
  3. **顶部横向标签栏与项目侧边栏 UI**：
     - 新增 `tabs.go`（`projectGroupView`、`projectRow`、`topTabsBar`、`sessionTabItem` 等）与 `tabs_test.go` UI 测试；
     - 调整 `view.go`、`panes.go`、`side.go`，在开启 `TopTabs` 时渲染顶部横向标签栏及空项目提示，并避免窗格/右侧面板头部重复占用顶部控制区。
  4. **项目级默认 Shell 与默认命令**：
     - 新增 `internal/shell/`（`list.go`、`list_windows.go`、`list_unix.go`、`list_test.go`）及改进 `internal/shell/account_windows.go`，用于探测主机可用 Shell（`pwsh`、Windows PowerShell、`cmd`、WSL 发行版、Git Bash 及 Unix shells）；
     - 新增 `project_shell.go`（`fetchShells`、`projectShellMenu`、`setProjectShell` 等），在 `view.go`（`projectContextMenu`、`projectCommandView`）为项目右键菜单增加“默认 Shell”子菜单与“默认命令…”弹窗；
     - 在 `internal/proto/proto.go`、`hosts.go`、`internal/daemon/`（`rpc.go`、`sessions.go`、`session.go`、`shellcmd.go`、`store.go`、`project_test.go`）实现 `host.shells`、`project.shell`、`project.command` RPC 与持久化恢复（并在 `project_order_test.go` 补充相关测试）。
- **同步上游时的冲突处理原则**：
  - `tabs.go`、`tabs_test.go`、`project_shell.go`、`internal/daemon/shellcmd.go`、`internal/shell/list*.go` 为独立新增文件，仅需随上游接口小幅适配；
  - `view.go`、`panes.go`、`side.go`、`app.go`、`hosts.go`、`settings_view.go` 及 `internal/daemon/*` 合并冲突时，保留上游新功能并保持 `a.set.TopTabs` 分支以及 `Project.Shell` / `Project.Command` 字段的持久化路径。

### P004：顶部会话标签页支持鼠标中键关闭

- **日期**：2026-11-15
- **目的**：在开启顶部横向标签页（`top-tabs`）时，支持使用鼠标中键直接关闭任意会话标签页（不切换当前激活标签与终端焦点，并沿用 `ConfirmClose` 与 Worktree 关闭确认）。
- **改动清单**：
  - `app.go`、`view.go`：维护并每帧清理 `tabMiddleClose` 状态；
  - `tabs.go`（`sessionTabItem`）：通过 `HandleInput` 捕获中键按下与抬起（`ev.Button == 2`），仅在非重命名、非拖拽且指针仍悬停在目标标签上释放时触发 `closeSession(sid, true)`；
  - `tabs_test.go`：新增 `TestTopTabsMiddleClickClose` 覆盖中键关闭、拖出取消、`CancelPress`、重命名中忽略及 `ConfirmClose` 确认逻辑。
- **同步上游时的冲突处理原则**：
  - `tabs.go` 与 `tabs_test.go` 为独立新增文件；合并 `app.go` 与 `view.go` 时保留 `tabMiddleClose` 字段及每帧清理逻辑即可。

### P005：自用更新源、纯手动 Windows 发布与 Windows 测试适配

- **日期**：2026-11-15
- **目的**：使桌面端/服务端更新检查与下载指向 `FlintyLemming/kero-win` 并使用自有密钥签名；工作流仅保留纯手动 Windows 桌面端发布，并将测试环境限定为 Windows 且确保 `go test ./internal/...` 在 Windows 下全绿。
- **改动清单**：
  1. **更新仓库与签名公钥**：
     - 修改 `mygo.json`（`updates.github`、`updates.publicKey`）、`internal/update/update.go`（`Repo`、`PublicKey`）以及 `scripts/install-server.sh`、`scripts/install-server.ps1`；
     - 使用 `go tool mygo keygen` 生成独立 Ed25519 密钥对，公钥写入仓库配置，私钥由用户配置到 GitHub Secret `MYGO_UPDATER_PRIVATE_KEY`。
  2. **GitHub Actions 工作流精简**：
     - 修改 `.github/workflows/release.yml`：移除 `push: tags: ["v*"]` 自动触发（仅保留 `workflow_dispatch`）；仅构建 `windows/amd64,windows/arm64` 桌面端，移除 `macOS`、`Linux` 及 `server` / `server-sign` 任务，将 `test` 任务限定为 `windows-latest`，并更新 `assets` 校验清单；
     - 修改 `.github/workflows/ci.yml`：将 `test` 任务改为 `runs-on: windows-latest`，保留 `go vet ./...`、`go test ./internal/...` 与 Windows `go build ./...`，移除跨平台/`kero-server` 构建、Server 安装脚本检查及自动调用 `server.yml` 的 `server` 任务；
     - 删除 `.github/workflows/server.yml`。
  3. **Windows 测试兼容性修复**：
     - `internal/daemon/fs_test.go`（`TestFSWrite`）与 `internal/git/git_test.go`（`TestWrite`）：改为断言写入前后权限位一致，兼容 Windows NTFS 无 POSIX `0755` 权限位；
     - `internal/daemon/project_test.go`（`TestProjectCreateNormalizesRelativeDirectory`、`TestResolveShellAndArgs`）：使用同一 `t.TempDir()` 下的 `t.Chdir` 避免 Windows 跨盘符 `filepath.Rel` 失败，并将 `wsl:Ubuntu` 用例收入 `runtime.GOOS == "windows"` 分支；
     - `internal/daemon/worktree_test.go`（`TestWorktreePath`）：在 Windows 下为虚拟绝对路径加上 `C:` 盘符；
     - `internal/git/git_test.go`（`TestLocal`）：将符号链接测试拆分子测试并在 Windows 无符号链接权限时跳过。
- **同步上游时的冲突处理原则**：
  - `mygo.json` 中保持 `FlintyLemming/kero-win` 与自有 `publicKey` 不被上游覆盖（`internal/update/update.go`、`scripts/install-server.*` 已随 P012 删除）；
  - `.github/workflows/release.yml` 与 `.github/workflows/ci.yml` 保持纯手动 `workflow_dispatch` 发布、Windows-only 构建与测试策略；若上游更新 `.github/workflows/server.yml`，保持删除状态（`git rm`）；
  - 上述 `internal/*/*_test.go` 合并时保留 Windows 兼容断言。

### P006：左上角 `+` 改为新建工作区与 Workspace 术语统一

- **日期**：2026-11-15
- **目的**：将左上角 `+` 从直接新建会话改为“新建工作区”，允许用户不选目录仅凭名称（或可选关联文件夹）并预设默认 Shell / 命令创建工作区，同时统一桌面端术语为 Workspace / 工作区 / ワークスペース。
- **改动清单**：
  1. **新建工作区弹窗与逻辑（`workspace.go`、`app.go`、`picker.go`）**：
     - 在 `App` 新增 `wsAsk *workspaceAsk`，新增 `workspace.go` 实现 `startNewWorkspace`、`workspaceView`、`submitNewWorkspace`、`chooseWorkspaceFolder` 与 `createWorkspace`；
     - 支持名称创建（无目录）及可选目录创建（本地 `mygo.Dialog.Open`，远程通过 `picker.go` 新增的 `folderPicker.onPick` / `pickFolderOn` 回调选目录并返回弹窗，保持表单状态）；
     - 支持多主机切换、默认 Shell 选择（`hostShellOptions`）、默认命令输入，并在创建后自动在其中启动初始会话并选中。
  2. **按钮重定义与界面适配（`view.go`、`panes.go`、`palette.go`）**：
     - 将展开侧边栏与标准模式折叠侧边栏的左上角 `+` 按钮从 `session.new` 改为 `project.new`（`startNewWorkspace(nil)`）；TopTabs 标签栏右侧 `+` 与左下角打开目录按钮保持原功能；
     - 在 `view.go`（拖拽防护、TopTabs 空工作区图标 `terminalIcon`）与 `palette.go`（远程无目录工作区详情格式、`wsAsk` 打开时禁用全局快捷键）补齐边界处理。
  3. **动作、Daemon 与本地化（`internal/actions/actions.go`、`actions.go`、`settings_search.go`、`internal/daemon/rpc.go`、`locales/*.json`、`locales/catalog_gen.go`）**：
     - 新增 `project.new`（`CmdOrCtrl+Shift+N` / `Ctrl+Shift+N`）并将 `project.open` 文案改为 `Open Workspace…`（保留原 ID）；
     - `internal/daemon/rpc.go` 的 `project.create` 支持在创建时直接保存 `Command` 与 `Shell`；
     - 统一 `locales/en.json`、`locales/zh-Hans.json`、`locales/ja.json` 中的 `Project / 项目 / プロジェクト` 术语为 Workspace，并新增弹窗词条，重新生成 `locales/catalog_gen.go`。
  4. **测试（`workspace_test.go`、`internal/daemon/project_test.go`）**：
     - 新增 `workspace_test.go` 与 `TestProjectCreateCommandAndShell` 覆盖上述交互、校验、RPC 参数与远程目录回填。
- **同步上游时的冲突处理原则**：
  - `workspace.go` 与 `workspace_test.go` 为独立新增文件，合入上游后按需适配内部接口即可；
  - 合并 `view.go`、`panes.go`、`picker.go`、`actions.go`、`internal/actions/actions.go`、`internal/daemon/rpc.go` 与 `locales/*.json` 时，保留左上角 `+` 的 `project.new` 绑定、`pickFolderOn` 回调、`project.create` 的 `Command`/`Shell` 字段保存及 `locales` 中的 Workspace 文案，并用 `go tool mygo generate` 重新生成 `locales/catalog_gen.go`。

### P007：最大化 / 全屏时右上角盲点关闭窗口

- **日期**：2026-11-15
- **目的**：在 Windows 等自绘窗口控制按钮（`showControls`）环境下，当窗口最大化或进入全屏时，遵循 Fitts's Law 将右上角关闭按钮的点击/悬停热区延伸至窗口最右上角边缘（`Top(0)`、`Right(0)`），使鼠标直接甩到最右上角盲点即可高亮并点击关闭窗口。
- **改动清单**：
  1. **通用角标控制栏布局（`platform.go`、`app.go`、`side.go`）**：
     - 抽象 `windowControlTarget` 接口与 `cornerControls` 布局辅助函数；在 `IsMaximized() || IsFullScreen()` 时将控制栏锚定到 `Right(0).Top(0)`，通过 `Margin` 保持最小化/最大化按钮与原有位置完全一致，同时将 `close-window` 按钮热区扩展到最右上角并通过 `Draw` 保留原 `28×26`、`Radius(6)` 悬停红底视觉；
     - 在 `App` 增加仅测试使用的 `testWin` / `testSetWin` 替身字段并统一通过 `resolveWindowTarget` 解析。
  2. **设置窗口同步支持（`settings_view.go`）**：
     - 将设置窗口控制按钮从被 `card.Clip()` 裁剪的卡片标题栏内移至与主窗口一致的顶层角落覆盖层（`settingsControls`），并在原标题栏右侧保留 `controlsW + 6` 占位宽度，使设置窗口在最大化或全屏时同样支持右上角盲点关闭。
  3. **测试（`platform_test.go`）**：
     - 新增 `TestCornerCloseButton`（覆盖 `TopTabs` 开/关与右侧边栏开/关的 4 种组合，验证普通窗口不误触、最大化/全屏最右上角悬停高亮与点击/滑动释放/双击关闭、不溢出外角背景及最小化/还原按钮正常）与 `TestSettingsCornerCloseButton`。
- **同步上游时的冲突处理原则**：
  - 合并 `platform.go`、`settings_view.go`、`side.go` 时，保留 `cornerControls`、`settingsControls` 及设置页卡片外部控件层（及标题栏占位），若上游调整 `barMid`、`cardGap` 或 `controlButtons` 尺寸需同步更新对应常量。

### P008：Workspace 顶部标签栏右键 `+` 选择 Shell 新建标签页

- **日期**：2026-11-15
- **目的**：在 Workspace 顶部标签栏中，保留左键点击 `+` 使用默认设置新建标签页的同时，支持右键 `+` 菜单选择特定 Shell 新建标签页，并显式跳过任何默认文件夹与默认命令设置。
- **改动清单**：
  1. **协议与守护进程（`internal/proto/proto.go`、`internal/daemon/sessions.go`）**：
     - 在 `proto.CreateParams` 新增可选字段 `NoDefaults bool`（`json:"noDefaults,omitempty"`），保持协议版本兼容；
     - 在 `Daemon.create` 中，当 `p.NoDefaults` 为 `true` 时跳过工作区默认目录（`pr.Dir`）、默认命令（`pr.Command`）与默认 Shell（`pr.Shell`）回退，令 `Dir` 为空以由 `pane.start` 回退至 `proto.Home()`。
  2. **客户端创建与右键菜单（`app.go`、`view.go`、`project_shell.go`、`tabs.go`）**：
     - 在 `App` 新增 `newSessionWithShell(h *host, projectID, shellID string)`，绕过 `NewSessionDir` / `NewSessionPath` 等默认目录解析，以 `NoDefaults: true` 与指定 `Shell` 在当前主机的当前工作区新建会话（同主机有活动会话时沿用 `After` / `Cols` / `Rows`）；
     - `iconButton` 返回 `ui.Element`；在 `project_shell.go` 新增 `App.newTabShellMenu`，列出目标主机可用 Shell（`hostShellOptions`）及未重复的本地自定义 `a.set.Shell`，并在 `tabs.go` 顶部标签栏的 `new-tab` `+` 按钮（含空工作区与有会话工作区分支）挂载该右键菜单。
  3. **测试（`internal/daemon/project_test.go`、`tabs_test.go`）**：
     - 新增 `TestCreateNoDefaultsSkipsWorkspaceDefaults` 与 `TestTopTabsNewTabRightClickShellMenu`，覆盖 `NoDefaults` 跳过工作区默认目录/命令/Shell 与默认 `NewSessionDir`、各分支右键菜单选择及自定义 Shell 条目。
- **同步上游时的冲突处理原则**：
  - 合并 `internal/proto/proto.go`、`internal/daemon/sessions.go` 与 `tabs.go` 时，保留 `CreateParams.NoDefaults` 字段及其在 `Daemon.create` 的短路逻辑，以及 `topTabsBar` 中 `new-tab` 按钮的 `a.newTabShellMenu` 绑定；
  - 若上游修改 `hostShellOptions` 或 `newSessionOn` 参数结构，需同步调整 `newTabShellMenu` 与 `newSessionWithShell`。

### P009：快捷键设置支持复制与粘贴（Copy / Paste）

- **日期**：2026-11-15
- **目的**：在“设置 → 快捷键”（`Settings → Keyboard`）与 `keybind` 配置中补齐“复制（Copy）”和“粘贴（Paste）”的可自定义/解绑快捷键项，并使其在菜单栏、终端窗格、Quick Terminal、文本输入框及浏览器窗格中协同生效。
- **改动清单**：
  1. **动作定义与国际化（`internal/actions/actions.go`、`locales/{en,zh-Hans,ja}.json`、`locales/catalog_gen.go`、`settings_search.go`、`palette.go`）**：
     - 在 `actions.All` 的 `Edit` 菜单分组中新增 `edit.copy`（macOS 默认 `CmdOrCtrl+C`，`pcKeys` 默认 `Ctrl+Shift+C`）与 `edit.paste`（macOS 默认 `CmdOrCtrl+V`，`pcKeys` 默认 `Ctrl+Shift+V`），并在 `words` 补充 `insert` 显示名；
     - 在 `locales/{en,zh-Hans,ja}.json` 新增 `actionCopy` / `actionPaste` 并运行 `go tool mygo generate` 重新生成 `locales/catalog_gen.go`；在 `settings_search.go` 补充检索关键词；在 `palette.go` 过滤这两个依赖当前焦点的 Edit 角色动作。
  2. **快捷键录制与配置序列化（`settings_view.go`、`internal/settings/config.go`）**：
     - `settings_view.go` 的 `keyNames` 新增 `ui.KeyInsert: "Insert"`，并在 `recordKey` 允许仅带 `Shift` 修饰的 `Shift+Insert` 录制；
     - `internal/settings/config.go` 的 `accelerator` 支持 `"insert"` 规范化为 `"Insert"`。
  3. **Edit 菜单与终端键位联动（`actions.go`、`app.go`）**：
     - 在 `actions.go` 新增 `App.editRoleItem`（复用 `RoleCopy` / `RolePaste`，在未配置或解绑时传入 `"none"` 避免 `mygo` 回落为默认 `CmdOrCtrl+C/V`）、共享 `parseAccelerator` 辅助函数（供 `menuShortcut` 与终端键位共用）及 `termKeybinds`（在自定义或解绑时移除主非 performable 默认绑定、按需注入新绑定并保留 Windows 下 `Ctrl+C` 的 performable SIGINT 退避行为）；
     - 在 `app.go` 的 `termOptions` 注入 `termKeybinds` 并在 `apply` 的 `anew` 条件监听 `edit.copy` / `edit.paste` 变更以刷新在线终端实例。
  4. **测试（`internal/settings/config_test.go`、`settings_test.go`）**：
     - 在 `TestKeybinds` 补充 `edit.copy` / `edit.paste`（含 `shift+insert`）配置往返测试；新增 `TestCopyPasteShortcuts` 覆盖设置页展示、设置搜索、`Shift+Insert`/`Alt+C` 录制持久化、菜单角色加速键、`termKeybinds` 及解绑行为；同步调整 `TestRecordShortcut` 测试视口高度（`1200`）以容纳新增行。
- **同步上游时的冲突处理原则**：
  - 合并 `internal/actions/actions.go`、`actions.go`、`app.go` 与 `locales/*.json` 时，保留 `edit.copy` / `edit.paste`、`editRoleItem` 与 `termKeybinds`；
  - 若上游修改 `Edit` 菜单项构造或 `termOptions` 参数，需保持 `RoleCopy` / `RolePaste` 对 `a.accelerator` 的引用，并在 `anew` 中继续追踪 `edit.copy` / `edit.paste` 变更，然后重新执行 `go tool mygo generate`。

### P010：Windows Runner 测试兼容性与发版日志

- **日期**：2026-11-15
- **目的**：修复在 GitHub `windows-latest`（开启 Developer Mode 符号链接权限的 Windows Server）上暴露的两个上游测试环境假定，并补齐 `mygo build -upload` 要求的 `CHANGELOG.md` 版本说明。
- **改动清单**：
  1. `internal/settings/config_test.go`（`TestSaveKeepsASymlinkedConfig`）：保存前记录 `os.Stat(dotfiles)` 权限位，保存后断言前后权限位一致，兼容 Windows NTFS（`-rw-rw-rw-`）。
  2. `internal/daemon/pty_windows_test.go`（`TestConsoleInheritCursor`）：跳过系统自带 `system` ConPTY（其在部分 Windows Server 构建下不重复输出冗余 `CUP` 序列），保留生产实际使用的 `bundled` ConPTY 验证。
  3. `CHANGELOG.md`：在顶部增加 `## 2.1.35-patch.2026111521` 章节以通过 `mygo build -upload` 校验。
- **同步上游时的冲突处理原则**：
  - 合并 `internal/settings/config_test.go` 与 `internal/daemon/pty_windows_test.go` 时保留上述 Windows 兼容断言/跳过条件；`CHANGELOG.md` 顶部保留当前发行版本章节。

### P011：恢复会话时重新执行工作区默认命令

- **日期**：2026-12-04
- **目的**：上游在 `kerod` 重启（开机、更新后重启后台服务等）恢复会话时只启动 Shell、不重跑任何命令。对设置了默认命令的工作区，这意味着每次重启后都要手动重新输入命令；改为恢复时自动重新执行工作区的默认命令。
- **改动清单**：
  1. **记录窗格是否跟随默认命令（`internal/daemon/session.go`、`internal/daemon/sessions.go`）**：
     - `pane` 新增 `projectCmd bool`；
     - `Daemon.create` 中未带 `NoDefaults`、未指定命令且非浏览器窗格的新会话标记 `takesCmd`（无论工作区当时是否已设置默认命令），并写入首个窗格的 `projectCmd`。分屏（`Daemon.split`）、`NoDefaults` 会话、自带命令的会话与浏览器窗格不标记。
  2. **持久化与恢复（`internal/daemon/store.go`）**：
     - `savedPane` 新增 `ProjectCommand bool`（`json:"projectCommand,omitempty"`），`saveState` 写入 `p.projectCmd`；
     - `restore` 按会话所属工作区查出当前 `Command` 传给 `restorePane(sid, sp, when, projectCmd)`；
     - 新增 `restoreCommand(sp, projectCmd)`：`sp.ProjectCommand` 为真（或旧状态无此字段但 `sp.Command` 恰为 `[]string{projectCmd}`）时视为跟随默认命令，工作区有默认命令则返回 `[]string{projectCmd}`；
     - `restorePane` 以该命令调用 `p.start(command, nil)`（与新建会话相同，命令结束后回到 Shell），同时将 `info.Command` 更新为本次执行的命令，并保留 `projectCmd` 供下次恢复使用；不跟随默认命令的窗格保持上游行为（只启动 Shell，`info.Command` 保留原值）。
  3. **测试（`internal/daemon/restore_command_test.go`，独立新增文件）**：
     - `TestRestoreCommand` 覆盖跟随/修改后/后设/清空/旧状态匹配/不匹配等判定；
     - `TestRestoreRunsProjectCommand` 用真实 Shell（Windows 下 `cmd`、Unix 下 `sh`）端到端验证：标记写入 `state.json`、修改默认命令后重启恢复执行的是新命令、分屏 / `NoDefaults` / 自带命令 / 浏览器窗格不执行，且再次保存后标记与命令保持。
- **同步上游时的冲突处理原则**：
  - `internal/daemon/restore_command_test.go` 为独立新增文件；
  - 合并 `internal/daemon/store.go` 时保留 `savedPane.ProjectCommand`、`saveState` 中的写入、`restore` 中按工作区查找默认命令、`restorePane` 的 `projectCmd` 参数与 `restoreCommand`；若上游调整 `restorePane` 的启动方式（如重新支持恢复程序），需确保默认命令仍会传给 `p.start`；
  - 合并 `internal/daemon/sessions.go` 与 `internal/daemon/session.go` 时保留 `takesCmd` 判定与 `pane.projectCmd` 字段。

### P012：移除服务端与远程主机、内置浏览器和命令行

- **日期**：2026-12-04
- **目的**：把 Kero 收敛为纯本地终端：删除所有“服务端 / 远程”的概念（设置里的主机页、远程主机连接、`kero-server` 服务端构建、`kerod` 网络监听与远程更新），同时删除内置浏览器窗格和 `kero` 命令行。本项完成时会话仍运行在本机 `kerod` 中，退出后继续运行；`kerod` 随后由 P013 移除。
- **改动清单**：
  1. **删除的目录与文件**：
     - 服务端与远程：`cmd/kero-server/`、`internal/remote/`、`internal/tailscale/`、`internal/service/`（systemd / launchd / 任务计划程序服务）、`internal/update/`（含 `sign/`，服务端构建的自更新）、`internal/daemon/listen.go`（含测试）、`internal/proto/remote.go`、`scripts/build-server.sh`、`scripts/install-server.sh`、`scripts/install-server.ps1`；
     - 命令行：`internal/cli/`、`internal/clilink/`、`internal/daemon/binfirst.go`、`cli_install_unix.go`、`cli_install_windows.go`、`automate.go`（含测试，`kero do` / `kero focus` 远程控制）；
     - 浏览器：`internal/adblock/`、`internal/proto/url.go`（含测试）、`browser.go`、`adblock.go`、`favicon.go`、`internal/daemon/browser_test.go`；
     - 应用层主机界面：`hosts_color.go`、`hosts_settings.go`、`hosts_view.go`、`hosts_test.go`、`picker.go`（远程目录选择器，含测试）、`internal/settings/hosts_test.go`；
     - 其他：`internal/shell/quote.go`（含测试，仅供远程 PowerShell 使用）、`icons/f7-globe.svg`、`icons/f7-chevron-left.svg`、`icons/f7-arrow-clockwise.svg`、`icons/f7-doc-on-doc.svg`、`icons/f7-arrow-up-right.svg`、`icons/f7-pencil.svg`；
     - 文档：`docs/cli.md`、`docs/remote.md` 及 `docs/ja/`、`docs/zh/` 下的同名文件。
  2. **`kerod` 与协议（`internal/daemon`、`internal/proto`、`internal/client`）**：
     - `daemon.go` 去掉网络监听、客户端列表、CLI 链接与服务管理（`underService`、`successor`、`linkCLI`、`clientList` 等），只保留本机 socket / 命名管道（P013 中进一步改为应用内的内存连接）；窗格环境不再注入 `KERO_SESSION`、`KERO_PANE`、`KERO_SOCKET`，并从继承环境中过滤 `KERO_SOCKET`；
     - `rpc.go` 删除仅供 CLI / 远程 / 浏览器使用的方法：`watch`、`send`、`read`、`select`、`do`、`notify`、`pane.report`、`wait`、`browser`、`browser.answer`、`pane.page`、`git.diff`、`fs.delete`、`paste.file`、`host.info`、`clients`；保留 `host.shells`（本机 Shell 列表）；
     - `store.go` / `sessions.go` 去掉浏览器窗格：旧版本保存的浏览器窗格在恢复时丢弃，只含浏览器窗格的会话随之移除（`internal/daemon/daemon_test.go`，独立新增）；`takesCmd` 不再判断 `URL`；
     - `fs.go` 去掉远程删除与粘贴上传；FS 相关参数类型移到新增的 `internal/proto/fs.go`；删除 `proto.Ago`、`Pane.Browser` 等；
     - `client.go` 的 `StartDaemon` 只启动本机可执行文件（不再经由服务管理器，P013 中已删除）；原 `cli.StopDaemon` 移到 `client.StopDaemon`（P013 起用于首次启动时停止旧版 `kerod`）；
     - `internal/build` 去掉 `Server` 标记；`kerod_build.go` 的 `//go:embed` 与依赖模块清单同步删减（`kerod_build.go` 已在 P013 删除）。
  3. **设置与配置（`internal/settings`）**：
     - 删除 `Hosts`、`Listen`、`ListenAllow`、`RemoteUpdates`、`RemoteControl`、`BlockAds`、`AdLists` 及 `settings.Reference`（仅 `kero config show` 使用）；
     - 新增 `retired` 键列表：`host`、`listen`、`listen-allow`、`remote-updates`、`remote-control`、`browser-block-ads`、`browser-filter-list` 读取时不报错，保存时自动清除（`internal/settings/retired_test.go`，独立新增）。
  4. **应用层（根目录）**：
     - `hosts.go` 重写为单一本机 `kerod` 连接（`a.kerod` / `a.local()`；P013 起为 `a.host`，连接应用内的会话引擎）；`app.go`、`view.go`、`tabs.go`、`side.go`、`panes.go`、`tray.go`、`quick.go`、`palette.go`、`workspace.go`、`worktree.go`、`project_order.go`、`project_shell.go`、`files*.go`、`backup.go`、`edits.go`、`paste.go`、`peek.go`、`find.go`、`icons.go` 去掉主机分组、主机标签 / 颜色、主机菜单、远程粘贴上传、远程目录选择器与浏览器窗格分支；路径拼接改用本地 `joinPath`（行为与原 `host.joinPath` 对本机一致）；
     - `actions.go` / `internal/actions` 删除 `cli.install`、`pane.browser`、`browser.address` 及动作的 `Remote` 标记；
     - 设置窗口删除 **主机**、**浏览器**、**命令行** 三页（含 Experimental 标签），`settings_search.go` 同步删除对应搜索词；
     - 窗格尺寸认领（Claim）不再依据系统空闲时间判断“用户去了另一台机器”（删除 `idleTime` / `watchReturn`），只在窗口获得焦点时认领，主窗口与 Quick Terminal 之间的认领保持不变。
  5. **本地化、依赖与文档**：
     - `locales/en.json`、`locales/ja.json`、`locales/zh-Hans.json` 删除 134 条不再使用的文案，改写 `setNewSessionFolderDetail`、`setEnvironmentDetail`，并重新生成 `locales/catalog_gen.go`；
     - `go.mod` / `go.sum` 删除 `github.com/BurntSushi/toml`、`github.com/coder/websocket`、`github.com/hashicorp/yamux`、`golang.org/x/term`；
     - `docs/sidebar.json` 去掉 Automation 分组；`docs/`、`docs/ja/`、`docs/zh/` 下 `changes`、`configuration`、`index`、`panes`、`quick-start`、`sessions`、`shortcuts`、`status` 删除 CLI / 远程主机 / 浏览器内容，状态上报改为直接介绍 OSC `7501`；更新 `README.md`、`RELEASING.md`。`website/` 与 `plans/` 保持上游原样未改。
- **同步上游时的冲突处理原则**：
  - 上游修改上述已删除的目录 / 文件（`cmd/kero-server/**`、`internal/cli/**`、`internal/clilink/**`、`internal/remote/**`、`internal/tailscale/**`、`internal/service/**`、`internal/update/**`、`internal/adblock/**`、`browser.go`、`hosts_*.go`、`picker.go`、`automate.go`、`docs/*/cli.md`、`docs/*/remote.md` 等）时保持删除状态（`git rm`）。
  - 上游在 `internal/daemon/rpc.go`、`daemon.go`、`store.go`、`sessions.go`、`internal/proto/proto.go` 中新增的远程 / CLI / 浏览器方法与字段不要合入；与本机会话相关的改动照常保留。若上游新增 CLI 专用 RPC，可直接丢弃。
  - 上游在 `app.go`、`view.go`、`side.go`、`tabs.go`、`settings_view.go`、`files*.go` 等文件中按主机分支的代码（`a.hostOf`、`h.remote()`、`g.host`、`a.from` 等）合并时折叠为本机逻辑（`a.local()`），浏览器窗格分支直接删除。
  - 上游新增的设置键若属于远程 / CLI / 浏览器，加入 `internal/settings/config.go` 的 `retired` 列表而非实现；合并 `locales/*.json` 后重新运行 `go tool mygo generate` 并删除无人引用的文案。
  - P011 中“浏览器窗格不跟随默认命令”的判定已随本项删除，合并 `sessions.go` 时无需恢复 `p.URL` 条件。

### P013：移除 `kerod`，会话引擎改在应用内运行

- **日期**：2026-12-04
- **目的**：在 P012 的基础上去掉最后一个独立进程 `kerod`：会话引擎随 Kero 启动、在 Kero 进程内运行，退出 Kero 即结束会话，下次启动时按 `restore-sessions` 恢复（含 P011 的默认命令重跑）。“退出后会话不再继续运行”为有意取舍。
- **改动清单**：
  1. **删除的文件**：`internal/daemon/socket_unix.go`、`internal/daemon/socket_windows.go`、`internal/daemon/peer_darwin.go`、`internal/daemon/peer_linux.go`、`internal/daemon/peer_other.go`、`internal/detach/`（整个包）、`kerod_build.go`、`kerod_build_test.go`。
  2. **会话引擎（`internal/daemon`）**：
     - `daemon.go`：以 `Start()` / `Close()` / `Dial()` 取代 `Run()`。`Start` 创建数据目录，取得 `kerod.lock`（与旧版 `kerod` 共用；`takeLock` 最多等待 `lockWait` = 5 秒，仍被占用则返回 `ErrRunning`），打开 `kero.log`（超过 4 MB 时截断），写入运行标记 `kero.running`（上次未正常关闭时在日志中记录 `the previous run did not close`），然后 `writeZshenv`、`restore`，并启动广播、保存、定时与 Git 跟踪循环；`Close` 只执行一次：结束全部窗格，保存历史与 `state.json`，此后不再写盘，删除运行标记并释放锁；`Dial` 返回一对内存连接并在另一端 `serve`。去掉信号处理、空闲自动退出、连接计数与 `executable()`；
     - 新增 `pipe.go`：带缓冲（每个方向上限 `pipeLimit` = 1 MB）、支持读写截止时间的内存 `net.Conn`，行为与 socket 一致（写入不等待对端读取）；
     - `store.go`：`saveState` / `saveHistories` 由 `saveMu` 串行化，`Close` 之后（`closed`）不再写盘；
     - `rpc.go`：`shutdown` 只结束全部会话并保存（应用随后退出），不再延迟停止引擎；
     - `lock_unix.go` / `lock_windows.go` 只保留 `lockFile`，删除 `notifyStop`；
     - 测试：新增 `start_test.go`（`TestStartClose`）与 `pipe_test.go`（`TestPipe`），`diagnostics_unix_test.go` 删除基于 `Run` 的两个用例。
  3. **协议与客户端（`internal/client`、`internal/proto`、`internal/build`）**：
     - `client.go` 删除 `Local`、`dial`、`StartDaemon`、`Connect`、`Attach`，保留 `ConnectVia` / `AttachVia`；`DaemonPID` 与 `StopDaemon` 只用于找到并停止旧版 Kero 留下的 `kerod`；
     - `proto.Welcome` 删除 `App`、`Build`；`SocketPath` / `StopEvent` 只供停止旧版 `kerod`；
     - `internal/build` 删除 `Daemon` 标记。
  4. **应用层（根目录）**：
     - `hosts.go`：`host` 持有引擎：`engine()` 首次调用时先 `client.StopDaemon()` 停止旧版 `kerod`，再 `daemon.Start()`；`closeEngine()` 关闭引擎；`connect()` 经 `client.ConnectVia` 连接，引擎被另一个 Kero 占用时提示 `connInUse`；删除重试、版本过期（stale）检测与 `daemonApp` / `daemonFP`；
     - `main.go`：`mygo.App.OnQuit` 调用 `closeEngine`；以 `kero __kerod`（旧版 Kero 启动 `kerod` 的方式）启动时直接退出；删除 `stopDaemon`；
     - `app.go`：连接状态精简为 `connConnecting` / `connReady` / `connFailed`；删除 `daemonStale`、`offerRestart`、`restartDaemon`；新增 `quit()`、`quitQuestion()`、`busyCount()`：从菜单、托盘、快捷键退出及无托盘时关闭最后一个窗口时，若有窗格运行着 Shell 以外的程序且开启了 `confirm-close`，先弹出确认。确认不放在 `OnBeforeQuit` 中，因为更新器的 `App.Relaunch()` 同样经过它，一旦阻止，重新启动就会变成普通退出；`quitAndEnd` 改为“彻底结束全部会话、不再恢复”；
     - `actions.go`、`tray.go`：退出菜单项与 `lastWindowClosed` 改为 `a.update(a.quit)`，去掉退出菜单项的 Tooltip；
     - `view.go`：删除底栏重启 `kerod` 的提示（`restartChip`），启动失败卡片提供“重试”；
     - `settings_view.go`、`settings_search.go`、`palette.go`：删除 **高级 → 后台服务** 分组、对应搜索词与命令面板的 **Restart Background Service**；**高级 → 数据** 新增 **日志** 行（显示 `kero.log` 所在位置）；
     - `workspace.go`、`worktree.go`：引擎未就绪时的提示改用 `connNotReady`；
     - 测试：`app_test.go` 的 `projectClient` 改用 `net.Pipe` + `client.ConnectVia`；`view_test.go` 以 `TestQuitAsksWhileProgramsRun` 取代 `TestRestartStaleDaemon`；`settings_test.go` 更新设置项文案与搜索期望。
  5. **本地化与文档**：
     - `locales/*.json`：删除后台服务、重启 `kerod`、更新后重启服务等文案（`svc*`、`restart*`、`setBackgroundService*`、`paletteRestartService*`、`commonRestartService`、`confirmRestartServiceTitle`、`footerServiceTip`、`updateRestartTip`、`updatedTitle`、`updatedDetail`、`connCantReach`、`menuQuitTip`），新增 `confirmQuitTitle`、`confirmQuitDetail`、`connCantStart`、`connInUse`、`connNotReady`，改写 `confirmQuitAllDetail`、`setRestoreSessions*`、`setSessionsDetail`、`setAskBeforeClosingDetail`、`statusConnecting*`、`emptyDetail`，并重新生成 `locales/catalog_gen.go`；
     - `docs/`、`docs/ja/`、`docs/zh/` 下 `index`、`quick-start`、`sessions`、`shortcuts`、`status`、`configuration` 改为“退出即结束、重开时恢复”的说明；`.github/ISSUE_TEMPLATE/bug_report.yml` 去掉 CLI / `kerod` 选项并指向 **设置 → 高级 → 数据 → 日志**；`RELEASING.md` 同步措辞；
     - 注释：`internal/settings/settings.go`、`internal/settings/config.go`（`restore-sessions`、`confirm-close` 说明）、`quick.go`、`internal/git/hide_windows.go`、`internal/daemon/pty_windows.go`。
- **同步上游时的冲突处理原则**：
  - 上游修改已删除的 `internal/daemon/socket_*.go`、`internal/daemon/peer_*.go`、`internal/detach/**`、`kerod_build.go`（含测试）时保持删除状态（`git rm`）。
  - 上游对 `daemon.Run` 的改动（启动顺序、新增循环、恢复、保存等）合入 `Start` / `Close`；与 socket、信号、空闲退出、连接计数、`executable()`、服务 / 进程分离有关的部分不要合入。上游 RPC 中依赖“客户端断开后 `kerod` 继续运行”的逻辑（如 `shutdown` 后延迟退出）按应用内引擎改写：引擎的生命周期由应用的 `OnQuit` 决定。
  - 上游对 `client.go` 中 `StartDaemon`、`Connect`、`Attach`、`dial` 的修改丢弃；保留 `ConnectVia` / `AttachVia` 与用于迁移的 `DaemonPID` / `StopDaemon`；`proto.Welcome` 不恢复 `App` / `Build`，`internal/build` 不恢复 `Daemon`。
  - 上游新增的“重启后台服务 / 版本过期提示 / 更新后重启 `kerod`”类界面与文案不要合入；合并 `locales/*.json` 后重新运行 `go tool mygo generate` 并删除无人引用的文案。
  - 保留 `main.go` 中的 `__kerod` 早退与 `OnQuit(closeEngine)`；锁文件名 `kerod.lock` 不要改（与旧版 `kerod` 互斥）；退出确认保持在 `a.quit()` 中，不要移到 `OnBeforeQuit`。

### P014：移除会话状态系统与 AI Agent 联动残留

- **日期**：2026-12-04
- **目的**：P001 移除 Coding Agent 专属功能后，仍保留了为 Agent 工作流设计的“会话状态”系统：标题 Spinner 与 OSC `7501` 判定的 `working` / `waiting` / `error`、“已查看 / 未读（完成未查看）”、状态通知、Dock 角标与弹跳、跳到需要你的会话、侧边栏底部计数，以及各处的状态图标（含工作区行与会话行上几乎常驻的灰色对勾）。这些都是 Agent 联动，本项整体移除，Kero 不再判断窗格“在忙什么”，只保留 Shell 退出（`exited`）这一种状态。起因是 `top-tabs` 模式下工作区行常驻的灰色对勾。
- **改动清单**：
  1. **协议（`internal/proto`）**：`Status` 只剩 `Idle` / `Exited`；删除 `Working`、`Waiting`、`Failed`、`Record`、`TitleBusy`、`NameLead`，`Pane` 删除 `Unread`、`Message`、`Kind`、`Progress`、`Records`、`Since`，`State` 删除 `Viewed`；`urgency` / `Lead` 只把已退出的窗格排在前面。状态从未写入 `state.json`，旧状态文件照常读取。
  2. **会话引擎（`internal/daemon`）**：
     - `osc.go` 只扫描 OSC `133`（`handleOSC` 只处理 `133;D`，供 P011 重跑默认命令判断命令结束），删除 OSC `7501` 的解析、记录、查询应答与 RIS 复位回调；
     - `session.go` 删除标题 Spinner 判定（`look`、`titleWorking` / `titleIdle`）、`seen` / `looked` / `records` / `reported`、`viewed()`、`dropLive()`；输入不再清除未读，退出不再置未读；
     - `daemon.go`、`rpc.go`、`sessions.go`、`store.go` 删除 `viewed`、`State.Viewed` 与 `Since`；`view` RPC 只让 Git 立即刷新所看会话的目录；
     - `git.go` 以统一的 `gitStep`（30 秒）取代 `gitWorkingStep`（4 秒）/ `gitIdleStep`，删除 `paneDir` / `use` 的 `working`；
     - 测试：`osc_test.go`、`session_test.go`（`TestProgramOutputLeavesStatus`：标题 Spinner、`7501`、响铃、通知都不改变状态）、`shell_test.go`、`daemon_test.go`、`project_test.go`、`git_test.go` 同步精简。
  3. **设置（`internal/settings`、`internal/actions`）**：
     - `Settings` 删除 `NotifyWaiting`、`NotifyDone`、`NotifyFailed`、`DockBadge`、`BounceDock`；`KeepAwakeModes` 只剩 `off` / `on`；`normalize` 校验 `SessionName` 与 `KeepAwake`；
     - `config.go`：删除 `notify-on-*`、`dock-badge`、`dock-bounce` 键，与 P001 遗留的 `resume-agents`、`session-history` 一起加入 `retired`；新增 `choiceKeyWas`，`session-name = lead` 读作 `focused`，`keep-computer-awake = working` / `agents` 读作 `off`；新增 `retiredActions`（`session.attention`、`conversation.resume`），解析时跳过对应 `keybind`；
     - `actions.go` 删除 `session.attention` 及其 Windows / Linux 默认键 `Ctrl+Shift+J`；
     - 测试：`retired_test.go` 新增 `TestRetiredStatusSettings`。
  4. **应用层（根目录）**：
     - `app.go`、`hosts.go`、`actions.go`：删除 `statuses`、`notify()`（状态通知、Dock 角标与弹跳、按状态保持唤醒）、`jumpTo` / `jumpToAttention` 与 `session.attention` 的菜单和分发；程序自己的通知（OSC 9 / 777 / 99，`event` 的 `notice`）保留；
     - `view.go`：`statusIcon` / `statusIconP` 改为只画退出标记的 `exitedIcon`；会话行删除状态持续时长、未读加粗、状态消息 Tooltip 与第二行状态消息（`rowDetail` 只返回分支改动或文件夹），按住 `Cmd` 显示的快捷键保留；删除项目头部“N 个需要你”、底栏计数（`footerChip`）、右键菜单“标记为已读”与 `ago`；
     - `tabs.go`：删除 `projectStatusSummary`，工作区行不再显示状态与“需要你”副标题；会话标签只在 Shell 退出时显示退出标记；
     - `panes.go`：窗格标题只在退出时显示退出标记，`paneChips` 只保留前台程序与“已退出 + 重新启动”；`palette.go` 会话项改为程序图标 / 退出标记；
     - `side.go`、`files.go`：删除 `sessionWorking` 及运行中每隔几秒重新读取 Changes / Files 的逻辑；
     - `awake.go`：删除 `awakeWorking` / `anyWorking`，保持唤醒只看 `on` / `off`；`theme.go` 删除 `attnSoft`、`done`、`onDone`（`attention` 仅作警告色保留）；
     - `settings_view.go`、`settings_search.go`：通知页只保留 **播放声音** 与 **发送测试通知**，会话命名去掉 `lead`，并删除对应搜索词；
     - 测试：删除 `awake_test.go`；`tabs_test.go` 以 `TestTopTabsProjectNoStatus` 验证工作区行在会话空闲、运行程序或退出时都不画状态；`view_test.go` 改写 `TestSidebarFooter`、`TestSidebarRows`、`TestSidebarSplitPanes`，以 `TestSidebarRowKeepsShortcut` 取代 `TestSidebarRowKeepsTime`；`palette_test.go`、`files_test.go`、`claim_test.go`、`project_order_test.go`、`side_test.go` 同步。
  5. **本地化与文档**：
     - `locales/*.json` 删除状态、需要你、底栏计数、`ago*`、权限 / 提问 / 登录、通知时机、Dock、`setNameLead`、`awakeWorking`、`actionJumpToAttention`、`toastNothingNeedsYou`、`sessionMarkRead` 等文案，新增 `setPlaySoundDetail`，改写 `emptyDetail`、`setSessionNameDetail`、`setSidebarRowsDetail`、`awakeDetail`，并重新生成 `locales/catalog_gen.go`；
     - `docs/status.md`（及 `ja`、`zh`）改名为 `notifications.md` 并重写为“通知”页，`docs/sidebar.json` 同步；首页、快速开始、会话、窗格、Changes、快捷键与配置页（中、英、日）删除状态与 Agent 相关描述（含 P001 遗留的对话恢复与历史、`Last Turn`、`Revert` / `Keep`）。`website/` 与 `plans/` 保持上游原样未改。
- **同步上游时的冲突处理原则**：
  - 上游对会话状态的任何修改（`proto.Status` 新增状态、`Unread` / `Message` / `Progress` / `Records` / `Viewed`、标题 Spinner 判定、OSC `7501` 解析、状态通知、Dock 角标、`session.attention`、底栏计数、`statusIconP` 的各状态分支、按状态刷新 Git / Changes / Files、`keep-computer-awake` 的工作中模式）一律不合入；上游在相关函数里夹带的非状态改动，按本项后的结构手工移植。
  - 上游在 `osc.go` 中新增的非 `7501` 序列处理可以合入，但保持“只把需要的 OSC 交给 `handleOSC`”的结构；`133;D` 的处理必须保留（P011 依赖）。
  - 上游在 `locales/*.json` 中新增或修改的状态类文案不要合入；合并后重新运行 `go tool mygo generate` 与 `go tool mygo i18n check`，并删除无人引用的文案。
  - 上游若恢复或改写 `docs/status.md`，保持本项的 `docs/*/notifications.md` 结构，只移植与程序通知、退出窗格相关的内容。

### P015：顶部标签栏新建按钮改为 Windows Terminal 式拆分按钮与下拉菜单

- **日期**：2026-12-04
- **目的**：参照 Windows Terminal 的新建标签页按钮，把顶部标签栏（`top-tabs`）右侧的 `+` 改为 `+ | ⌄` 拆分按钮，并以下拉菜单集中提供按 Shell 新建、设置、命令面板与关于。
- **改动清单**：
  1. **拆分按钮与下拉菜单（新增 `newtab.go`）**：
     - `newTabButton`：`+`（`ButtonBase`，标签仍为 `a.tip(ActionNewSession, "session.new")`，左键行为不变）与 `⌄`（`ui.MenuBase`，状态 `App.newTabMenu`）组成一组，悬停或菜单打开时共用 `rowHover` 底色并显示 1px 分隔线（`splitHalf` 负责各半的悬停 / 按下样式）；菜单面板在 `Popup` 内用 `AttachTo(group, AnchorBottomStart, AnchorTopStart)` 改挂到整个按钮组下方，与 `+` 左对齐；
     - 右键 `+` 由原生 `ContextMenu`（P008 的 `newTabShellMenu`，已删除）改为 `ui.ContextMenuBase`（状态 `App.newTabContext`），与 `⌄` 共用 `newTabItems`，在点击处显示；
     - `newTabItems` / `newTabRow`：面板沿用 `menu()` 的底色与阴影（圆角 9、最小宽 280），每项为图标 + 标签 + 右侧快捷键，高亮为浅色底（`menuHighlight`，不用强调色）；Shell 项之后为分隔线与 **设置**（`settings.open`）、**命令面板**（`palette.open`）、**关于**（`showAbout`）；
     - `newTabShells`：Shell 列表 = `shellOptions()` + 不在其中的 `a.set.Shell`；`shellIndex` 先按 ID / 路径精确匹配，再按程序名（如 `pwsh.exe` → `pwsh`）匹配，用于去重和标记 `+` 会启动的默认 Shell（工作区 `Shell` → 设置 `Shell` → `shell.Login()`），默认项加粗；
     - `shellIcon`：Kero 自绘的彩色圆角图块 SVG（渐变底 + 白色 `>_` 或 `$`，命令提示符带标题栏，WSL 按发行版名称取色），按颜色与字形缓存；`paletteIcon`（闪电）与 `aboutIcon`（问号）为单色自绘图标。
  2. **快捷键（`palette.go`、`newtab.go`）**：`shortcuts()` 新增 `Ctrl+Shift+1..9`（`shellKeyMods` + `shellKeys`）调用 `newShellSession(i)`，按菜单顺序以第 i 个 Shell 调用 `newSessionWithShell`（`NoDefaults`），顶部标签页模式取当前工作区（`newTabProject`），侧边栏模式取当前会话所在工作区；菜单项同时设置 `KeyShortcuts` 供辅助技术读取。
  3. **关于（`settings_view.go`）**：`settingsState` 新增 `revealOnce`；`searchSettings` 在没有搜索词时把它交给 `searchReveal` 一次，`showAbout` 清空搜索词、打开 **设置 → 通用** 并滚动到 **版本** 行。
  4. **本地化**：`locales/*.json` 新增 `tabsNewSessionMenu`、`tabsCommandPalette`、`tabsAbout`，并重新生成 `locales/catalog_gen.go`。
  5. **测试（`tabs_test.go`）**：`TestTopTabsNewTabRightClickShellMenu` 改为在窗口内菜单中点选；新增 `TestTopTabsNewTabSplitMenu`（菜单内容与位置、点选与键盘选择、`Ctrl+Shift+N`、命令面板）、`TestNewTabShells`（默认 Shell、去重与自定义 Shell、`shellKindOf`）与 `TestAboutRevealsVersion`。
- **同步上游时的冲突处理原则**：
  - `newtab.go` 为独立新增文件；合并 `tabs.go` 的 `topTabsBar` 时保留两处 `a.newTabButton(...)` 调用（取代 `iconButton(c, "new-tab", ...)`）。
  - 合并 `palette.go` 的 `shortcuts()` 时保留 `shellKeys` 循环；若上游新增占用 `Ctrl+Shift+数字` 的快捷键，需在两者间取舍并同步 README 第 15 节。
  - 合并 `settings_view.go` 时保留 `revealOnce` 字段及 `searchSettings` 中无搜索词时的一次性滚动；若上游调整 `updatesGroup` 的版本行标签（`SetVersion`），同步 `showAbout`。
  - 若上游修改 `shellOptions` / `hostShellOptions` 或 `newSessionWithShell` 的参数结构，同步调整 `newTabShells` 与 `newShellSession`。

### P016：同步上游 `v2.1.36`（仅终端相关）

- **日期**：2026-12-04
- **上游范围**：`09eb1d4..v2.1.36`（`0ed22c5`，共 12 个提交），以 `git merge v2.1.36` 合入，冲突按本台账各项原则解决。上游这 12 个提交因此都记为已合并（未合入的部分在合并时撤销），下次同步只会带来 `v2.1.36` 之后的提交。
- **合入**：
  1. `46c17f8`：MyGo 升级到 `v0.9.1-0.20261114072636-ec96dbe0c477`（`Ctrl` / `⌘` 点击折到下一行的链接时打开完整链接）。`go.mod` / `go.sum` 随之加入 MyGo 打包工具的间接依赖，仍不含 P012 已删除的 `BurntSushi/toml`、`coder/websocket`、`hashicorp/yamux`、`golang.org/x/term`；发布工作流使用的 `go tool mygo build -platform … -upload` 参数未变。
  2. `0d533d9`：新增配置项 `font-zoom`（默认 `true`；为 `false` 时 `Ctrl` / `⌘` + 滚轮、放大 / 缩小 / 实际大小快捷键与菜单不再改变字号），含 `internal/settings` 的 `TestFontZoom` 与中、英、日配置文档。
  3. `6f7029e`：Files 标签行的右键菜单新增 **在{文件管理器}中显示**、**复制路径**、**复制相对路径**，以及上游名为 “Send to the Agent / 发送给智能体” 的一项。本分支把该项改为中性的 `filesInsertPath`（“Insert Path in Pane / 在窗格中插入路径 / ペインにパスを挿入”），行为不变：与把该行拖到窗格上相同，输入按窗格 Shell 转义的路径、不按回车（`a.insertPath`）。`files_ops.go` 中上游按主机区分的分支折叠为本机逻辑（`fileDrag` 只有 `path`）；`files_test.go` 的 `TestFilesRowMenu` 改用本机的 `dirs` 键，期望路径改用 `joinPath`（Windows 下为 `\`）；`docs/*/changes.md` 同步改为中性措辞。
  4. `0cecf49`、`5271d6d`、`54fd18f`：会话输出帧读入复用的缓冲（`proto.FrameReader`）、控制消息一次解析且 `proto.ReadLine` 不再复制放得进缓冲区的行、写出的帧使用 `proto.GetFrame` / `proto.PutFrame` 池化缓冲。本分支应用内连接 `internal/daemon/pipe.go` 的 `Write` 会把数据复制进自己的缓冲区，写完后 `PutFrame` 归还缓冲是安全的。`internal/client/read_test.go` 的 `stateLine` 去掉已删除的 `Working` / `Waiting` / `Message`（改为运行 `npm` 的空闲窗格与已退出窗格）。
  5. `68455e7`：新增 `internal/heapdump`（环境变量 `KERO_HEAP_PROFILE`）。只在 `main.go` 中调用 `heapdump.Enable()` 与 `mygo.App.Run()` 返回后的 `heapdump.Dump()`：会话引擎在应用进程内运行，应用的堆分析已包含引擎，因此不合入上游 `daemon.Run` 中 `kerod` 自己的 dump 与 `kerod_build.go` 的 `//go:embed` 改动。Windows 没有 `SIGUSR1`，只在退出时写出。
  6. `0ed22c5`：版本改为 `2.1.36-patch.2026120421`；`CHANGELOG.md` 不保留上游 `## 2.1.36` 原文，把适用于本分支的条目（连同 P011–P015 尚未写入的发版说明）并入 `## 2.1.36-patch.2026120421`。
- **未合入**：
  - `c9cc86a`（CodeBuddy Code）、`348fe0f`（PiG）：Coding Agent 识别、Hook、Skill 与对话恢复，相关代码已随 P001 删除；
  - `ffffc81`（Dock 角标 `dock-badge` 计数模式）：Dock 角标已随 P014 删除，`dock-badge` 仍在 `retired` 列表中，旧配置里的新取值（`waiting-and-unread` 等）同样被忽略；连同 `awake.go` 中自动合并进来的 `dockBadgeName` / `dockBadgeIn` 与 `internal/settings` 中的 `DockBadge` 类型一并撤销；
  - `669ad8c`（远程主机安装前检查 glibc，`scripts/install-server.sh`）：远程安装已随 P012 删除；
  - 上述提交对 `docs/*/agents.md`、`docs/*/remote.md`、`docs/*/status.md`、`internal/cli/**`、`internal/detect/**`、`kerod_build.go`、`scripts/install-server.sh` 的修改保持删除状态，对 `docs/*/sessions.md`、`docs/*/configuration.md` 中 Agent / 远程 / `kerod` 段落的修改保留本分支原文。
- **测试**：`go vet ./...` 与 `go test ./internal/...` 通过；根目录包中 `TestFilesRowMenu` 通过，另有 10 个用例（`TestFilesTab`、`TestViewerEdits`、`TestUnsavedOutlastQuit`、`TestFilesTabChanges`、`TestDragFileIntoPane`、`TestPasteImage*`）在 Windows 上失败，合并前的 `e0d3c0a` 上失败情况完全相同（测试按 Unix 路径与权限位编写；CI 只运行 `./internal/...`）。
- **同步上游时的冲突处理原则**：
  - `locales/*.json` 中的 `filesInsertPath` 是本分支改名后的键；上游若修改 `filesSendToAgent` 的文案，保持本分支的中性文案，不恢复“智能体”措辞，合并后重新运行 `go tool mygo generate`。
  - 保留 `main.go` 中的 `heapdump.Enable()` / `heapdump.Dump()`；上游对 `daemon.Run` 中 heapdump 的改动不要合入（引擎在应用进程内）。
  - 合并 `internal/proto/frame.go` 与 `internal/daemon/session.go` 时保留 `FrameReader`、`GetFrame` / `PutFrame` 及 `attachment` 中的归还；若修改 `pipe.go` 使 `Write` 不再复制数据，需同时去掉 `attachment.write` 中的 `PutFrame`。

### P017：Windows 下新建窗格自动加载最新系统与用户环境变量

- **日期**：2026-12-07
- **目的**：Kero 在 Windows 上采用单实例锁 + 常驻系统托盘 + 进程内会话引擎（P013），`Daemon.environment` 原先直接复制 `os.Environ()`（进程启动时冻结的 PEB 环境块）。当用户用 `winget` 安装新工具或在系统设置中更新环境变量后，新建 PowerShell 7 等标签页仍拿到旧 `PATH` / 环境变量，必须彻底退出托盘中的 Kero 再重开才能生效。本项改为在每次启动窗格时按需从 Windows 用户令牌重建最新环境块（与 Windows Terminal 默认行为一致）。
- **改动清单**：
  1. **按需获取 Windows 最新环境块（新增 `internal/daemon/env_windows.go`、`internal/daemon/env_other.go`）**：
     - `env_windows.go` 新增 `freshWindowsEnvironment()`：显式以 `windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE` 调用 `windows.OpenProcessToken`（避免 `GetCurrentProcessToken` / `OpenCurrentProcessToken` 仅带 `TOKEN_QUERY` 导致 `CreateEnvironmentBlock` 静默丢失 `USERNAME` / `USERDOMAIN`），调用 `tok.Environ(false)` 获取当前用户的最新 Machine + User + Volatile 环境块并 `defer tok.Close()`；
     - `baseEnvironment()` 通过 `resolveBaseEnvironment` 在失败或空块时安全回退到 `os.Environ()`；非 Windows 平台（`env_other.go`）直接返回 `os.Environ()`；
     - 新增 `lookPathFresh` 供 `userShell()` 在 Windows 下优先从最新 `PATH` 解析配置中的裸 Shell 名。
  2. **窗格环境构建修复（`internal/daemon/daemon.go`）**：
     - `Daemon` 新增仅用于测试注入的 `baseEnv func() ([]string, error)`；
     - `Daemon.environment()` 改为基于 `baseEnvironment()`（或 `d.baseEnv`）构造，保留优先级：`fresh base` → 过滤黑名单 → Kero 终端变量 → `settings.Load().Env` → `extra`；
     - `stripEnvKey` 在 Windows 下按大小写不敏感匹配黑名单及前缀，并补充过滤 `WT_SESSION` 与 `WT_PROFILE_ID`；跳过缺失 `=`、空键名（含回退时的 `=C:=...` 隐藏盘符变量）或含 `\x00` 的异常项；
     - `LANG` / `LC_ALL` / `LC_CTYPE`（以及非 Windows 的 `PATH` 兜底）改为检查已构造的 `env` 切片（Windows 下大小写不敏感），不再读取可能过期的 `os.Getenv`；
     - `userShell()` 解析配置中的裸 Shell 名称时先查 `lookPathFresh`，再回退 `exec.LookPath`。
  3. **ConPTY 环境块排序与子进程 `PATH` 解析（`internal/daemon/pty_windows.go`）**：
     - `environmentBlock()` 跳过格式非法或含 `\x00` 的条目，并按变量名大写 UTF-16 序（case-insensitive ordinal Unicode order）稳定排序以符合 Win32 `CreateProcessW`（`CREATE_UNICODE_ENVIRONMENT`）要求，且不修改调用方切片；
     - 新增 `resolveExecutable(path, env)`，在 `ptyProc.spawn()` 中当 `o.Path` 不含路径分隔符或盘符时优先依据子进程 `o.Env` 中的 `PATH` / `PATHEXT` 解析（跳过同名目录、支持带引号的 `PATH` 目录，找不到时原样回退），避免新安装的 Shell 因不在父进程旧 PEB `PATH` 中而无法启动。
  4. **测试（新增 `internal/daemon/env_test.go`、`internal/daemon/env_windows_test.go`）**：
     - `env_test.go` 覆盖同一 `Daemon` 连续创建窗格模拟 `winget` 更新（新增 `Path` 项、新增/修改/删除变量）、大小写不敏感黑名单与覆盖、异常条目过滤、优先级（base < Kero < `settings.Env` < `extra`）、`LANG`/`LC_ALL`/`LC_CTYPE` 读取已构造环境而非 PEB，以及错误/空块回退至 `os.Environ()`；
     - `env_windows_test.go` 覆盖真机只读 `freshWindowsEnvironment()`（断言含 `SystemRoot`、`ComSpec`、`Path`、`USERPROFILE`、`TEMP`、`USERNAME`、`USERDOMAIN`）、隔离父进程旧 PEB 变量、16×10 并发 `-race` 校验、`environmentBlock()` 排序与 UTF-16/双 NUL 校验、`resolveExecutable()` 边界用例，以及 ConPTY 端到端启动验证。
- **同步上游时的冲突处理原则**：
  - `internal/daemon/env_windows.go`、`env_other.go`、`env_test.go`、`env_windows_test.go` 为独立新增文件；
  - 合并 `internal/daemon/daemon.go` 时保留 `Daemon.baseEnv`、`resolveBaseEnvironment`、`stripEnvKey`、`Daemon.environment` 的 `baseEnvironment()` 入口与 `getenv` 判定，以及 `userShell()` 中的 `lookPathFresh`；若上游在 `environment` 中新增剥离键或注入变量，并入 `stripEnvKey` / `set` 即可；
  - 合并 `internal/daemon/pty_windows.go` 时保留 `spawn` 中的 `resolveExecutable(o.Path, o.Env)` 与 `environmentBlock` 的排序及校验逻辑；若上游改用自带的环境刷新实现，需核对其是否使用 `TOKEN_QUERY | TOKEN_DUPLICATE` 以防丢失 `USERNAME` / `USERDOMAIN`。

### P018：命令窗格原地重连与重跑工作区默认命令

- **日期**：2026-12-22
- **目的**：Windows PowerShell 下带默认命令（如 `ssh xxx`）的工作区通过 `-NoExit` 启动，连接断开或命令结束后会停留在本地 PowerShell 提示符（`PS>`），窗格仍保持 `Idle`（`s.proc != nil`）。原有的 `pane.restart` 对存活 Shell 会直接拒绝，对已退出窗格又只启动纯 Shell、不重跑工作区默认命令，且 UI 完全未使用 `CommandExit`。本项支持在当前窗格内安全原地重连并重跑工作区当前默认命令（保留回滚缓冲与终端会话，不新开标签页），修复 `pane.restart` 在已退出窗格与安全回退提示符下的行为，并在界面中提供显式重连入口。本项不包含 PSReadLine 按窗格历史隔离（Plan B，另行处理）。
- **改动清单**：
  1. **协议（`internal/proto/proto.go`）**：
     - `proto.Pane` 新增可选字段 `FollowsProjectCommand bool`（`json:"followsProjectCommand,omitempty"`）与 `CanReconnect bool`（`json:"canReconnect,omitempty"`），`proto.Version` 保持 3，不提升协议版本，保持既有状态文件与客户端兼容。
  2. **会话引擎与原地重连（`internal/daemon/session.go`、`sessions.go`、`store.go`、`reconnect_test.go`）**：
     - `session.go`：新增串行化的原地 `pane.respawn(command, banner)` / `respawnLocked(command, preserveCommand, banner)`：在 `s.mu` 下快照 `ID/Dir/Cols/Rows/cellW/cellH/shell/extraEnv` 后于锁外调用 `startPTY`（按 P017 实时构建环境）；启动后重新加锁检查 `s.closed`（已关闭则关闭新进程避免泄漏）；在 `s.mu` 下原子替换 `old := s.proc`，更新 `s.proc/shellPID/marksExit/isWSL/startedAt/PID/Dir/Shell/Command`，清空 `CommandExit/ExitCode/Process/ProcessDir/Runtime/fgPGID/fgActive/reconnectReady/osc`，按新命令重新设置 `awaiting = len(command) > 0 && marksExitSpec(spec)`，补齐启动期间发生的尺寸/像素变化，保留原 `s.term` 与已挂载 mirror，并在启动新 `pump` 前向 `s.term` 写入安全终端复位（`\x1b[?1047l` 及鼠标/焦点/括号粘贴/光标/颜色复位，不使用会破坏主屏文本的 `?1049l`）与暗色分隔横幅，置 `proto.Idle` 并调用 `frame()`；解锁后经共享 `closeProc` 关闭旧进程（2 秒强杀超时）、启动新 `pump` 并调用 `d.changed()`；
     - `start()` 改用 `respawnLocked(..., preserveCommand=true, "")`，使自带命令的已恢复窗格在运行纯 Shell 时仍保留 `info.Command`（兼容 P011）；create / restore 调用方自行设置 `info.Command`；
     - `pane.pump` 改为调用 `outputProc(proc, p)`，当 `proc != s.proc` 时丢弃旧进程残留输出（保留 `output` 供现有测试使用）；
     - 修复 `pane.restart()`：不再在 `startPTY` 成功前篡改窗格状态或写入横幅；`s.proc == nil`（Shell 已退出）时通过 `resolvedCommandLocked` 解析命令并 `respawn`（横幅 `[Restarted]` / `[Restarted: <cmd>]`），不再只启动纯 Shell；`s.proc != nil`（存活本地回退提示符）时仅在 `canReconnectLocked` 安全条件满足时以 `[Reconnecting: <cmd>]` 原地重连，并在 `respawnMu` 下复核实时 `proc.Foreground()`，存在前台程序、无可解析命令、启动命令仍在运行、WSL 或 `cmd` 启动 1 秒宽限内均返回明确错误且不终止旧进程；
     - `tick` 跟踪 `fgActive` 与 `reconnectReady`，在前台进程 / `Process` / `Runtime` / `CanReconnect` 变化时返回 `changed=true` 以触发 `d.changed()`；`exited` 清空前台与重连状态，并继续以 `s.proc != proc` 忽略旧进程退出；新增 `resolvedCommandLocked` / `canReconnectLocked` 辅助函数；
     - `sessions.go`：`sessionInfo` 填充 `FollowsProjectCommand = p.projectCmd` 与 `CanReconnect = p.canReconnectLocked(projectCmd, now)`（不修改 `p.reconnectReady`，保持其仅由 `tick` / `respawnLocked` / `exited` 独占维护，避免非广播读取路径提前消费 `CanReconnect` 状态转换）；新增 `projectCommandByIDLocked` / `projectCommandLocked` / `projectCommand`；`startPane` 增加 `projectCmd bool` 参数，在 `start` 前设置 `pn.projectCmd`（分屏传入 `false`）；
     - `store.go`：`restorePane` 保持 `p.projectCmd = takes`、设置 `FollowsProjectCommand: takes`，并对跟随默认命令的窗格将 `info.Command = slices.Clone(command)`（清空工作区默认命令时同步清掉过期窗格命令；自带命令窗格保留 `sp.Command`）；
     - `osc.go` 与 `rpc.go` 无需改动：既有 `handleOSC` 已在 `133;D` 写入 `CommandExit` 并调用 `d.changed()`，既有 `restart` RPC（`proto.IDParams{ID: paneID}`）委派给 `pn.restart()`，现同时覆盖已退出窗格重启与安全本地回退提示符原地重连；
     - 命令解析与 `CanReconnect` 契约：跟随工作区默认命令（`projectCmd`）的窗格取所属工作区当前 `Project.Command`（工作区命令清空时不回退到过期 `info.Command`）；否则取 `pane.info.Command`；均无时为 `nil`（已退出窗格重启纯 Shell，存活窗格拒绝重连并报错 `has no command to reconnect`）。`CanReconnect` 仅在 `Status == Idle` 时可能为真，要求 `proc != nil`、终端未关闭、可解析命令非空、缓存前台为空（`Process == "" && Runtime == "" && !fgActive`），且：使用退出标记的 Shell（pwsh / Windows PowerShell / POSIX / Git Bash）要求 `!awaiting && CommandExit != nil`；`cmd` 等无退出标记 Shell 要求启动时确实带有命令（`ranCommand`）、启动后经过 `noExitMarkGrace`（1 秒）且无前台子进程；WSL 恒为 `false`（存活 `restart()` 返回明确错误，已退出 WSL 窗格仍正常重启）；对 `CommandExit == nil && !awaiting` 的标记 Shell 存活重连返回清晰错误（`has no exited startup command to reconnect`）；
     - 测试（新增 `internal/daemon/reconnect_test.go`）：覆盖 `CanReconnect` 状态转换、命令优先级、respawn 保留回滚缓冲/离开备用屏/已挂载 mirror、丢弃旧进程残留输出与旧进程退出、OSC 重新设防、已退出窗格重启与回退/失败保持原状态、标记 Shell 存活重连 RPC 与前台/未退出/`CommandExit == nil && !awaiting` 回归/启动失败拒绝、`cmd` 1 秒宽限（含先读取 `state` 不消费 `reconnectReady` 转换的回归）与 WSL/前台检查。
  3. **UI 入口、动作与本地化（`panes.go`、`view.go`、`palette.go`、`actions.go`、`app.go`、`settings_search.go`、`locales/*.json`、`reconnect_test.go`）**：
     - `panes.go`：`Status == Idle && Process == "" && canReconnect(p)` 时，`reconnectBar` 在终端底部居中浮出提示条（叠加显示，不改变终端行数；`Bottom(48)` 避开末行提示符）：“连接已断开”（`ssh`）/“命令已退出” + “重新运行 {command}”按钮（`restart-<paneID>`，调用 `a.restartSession(p.ID)`，命令超过 `maxRunAgain` 截断）+ 忽略按钮（`app.go` 的 `reconnectDismissed` 按窗格 ID 记录 Shell PID，换新 Shell 后重新显示；点击重新运行后同样立即隐藏以防双击重复发送，失败时恢复并 toast；窄 / 矮窗格下精简内容、贴底或不显示），点击后焦点回到终端；`paneChips` 仅显示 attention 色状态标签，不带按钮与退出码，悬停提示展示即将重跑的命令与 `pane.restart` 快捷键；既有已退出标签+重启按钮与前台程序标签保持不变；新增 `canReconnect`、`restartable`、`restartTarget`、`focusedPane`、`reconnectCommand`、`reconnectStatus`、`reconnectTip` 辅助函数；
     - `view.go`：展开侧边栏 `paneRow` 右键菜单在 `restartable(p)` 时增加重启/重连项（带 `pane.restart` 快捷键）；`sessionMenu` 改用 `restartTarget(s)`（优先 lead 窗格，其次焦点窗格，再次首个已退出或可重连窗格）在存活回退提示符显示“重连”/已退出显示“重启”，并显式发送目标窗格 ID；
     - `tabs.go` 与 `internal/actions/actions.go` 未改动：顶部标签页复用 `view.go` 的 `sessionMenu`，动作 ID 保持 `pane.restart` 与默认快捷键 `CmdOrCtrl+Shift+R`（Windows `Ctrl+Shift+R`）不变；
     - `palette.go`、`settings_search.go`、`actions.go`、`app.go`：命令面板当前窗格可安全重连时把 `pane.restart` 标题切为“重连窗格”（`actionReconnectPane`）并加入重连关键词；`settings_search.go` 的 `actionWords["pane.restart"]` 补充 `reconnect reattach resume 重连 再接続`；`actions.go` 为 `pane.restart` 增加空焦点保护；`app.go` 的 `restartSession` 增加空 ID 保护与注释，且 `a.call(..., nil)` 将后端拒绝（前台运行/WSL/无命令等）以不透明 toast 呈现；
     - `locales/{en,zh-Hans,ja}.json` + 重新生成的 `locales/catalog_gen.go`：新增 `actionReconnectPane`、`commonReconnect`、`paneCommandExited`、`paneDisconnected`、`paneRunAgain`、`paneReconnectDismiss`、`paneReconnectTip`、`paneReconnectDefaultTip`；
     - 测试（新增根目录 `reconnect_test.go`）：覆盖底部提示条的状态文案、按钮发送 `restart` RPC、长命令截断、忽略与换 Shell 后重现、窄窗格布局、提示中的工作区命令（含清空默认命令时不回退旧 `p.Command`）/快捷键、前台程序隐藏重连入口、已退出窗格重启回归、`pane.restart` 动作、会话与顶部标签页右键菜单、命令面板入口与执行、设置搜索关键词、后端错误 toast。
- **同步上游时的冲突处理原则**：
  - `internal/proto/proto.go` 保留 `Pane.FollowsProjectCommand` 与 `Pane.CanReconnect` 可选字段且不提升 `proto.Version`；若上游新增 `Pane` 字段，按同样 `omitempty` 风格并存；
  - 合并 `internal/daemon/session.go` 时保留串行化 `respawnLocked`、`outputProc` 的 `proc == s.proc` 防护、`restart` 失败不提前篡改状态的修复、`resolvedCommandLocked` / `canReconnectLocked` 及存活重连的前台/宽限期/WSL 检查；终端复位必须保持使用 `\x1b[?1047l` 而非 `?1049l`（libghostty 在主屏收到 `?1049l` 会破坏已保留的回滚文本）；若上游改动 `start` / `restart` / `pump` / `exited`，确保旧进程退出与残留输出仍被隔离，且 `s.osc`、`awaiting`、横幅与 reset 写入顺序正确；
  - 合并 `internal/daemon/sessions.go` 与 `store.go` 时保留 `FollowsProjectCommand` / `CanReconnect` 计算、`startPane` 的 `projectCmd` 参数与 `restorePane` 的 `projectCmd` / 克隆命令语义；复用 `osc.go` 的 `133;D` 推送与 `rpc.go` 的 `restart` RPC 委派，不要恢复 P011 已删除的浏览器窗格判断；
  - 合并 `panes.go`、`view.go`、`palette.go`、`actions.go`、`app.go`、`settings_search.go` 与 `locales/*.json` 时，保留终端底部 `reconnectBar` 与标题栏状态标签、`paneRow` / `sessionMenu` 重连项、命令面板标题切换与重连关键词、`pane.restart` 动作 ID 与空 ID 保护以及后端错误 toast；注意保持 P015 的 `Ctrl+Shift+1..9` 与 `newtab.go` 拆分按钮结构；合并本地化后重新运行 `go tool mygo generate` 与 `go tool mygo i18n check`。

---

## 定期同步上游操作流程

每次需要同步 `Upstream/main` 时，按以下步骤执行：

1. **拉取上游更新**：
   ```sh
   git fetch Upstream --tags
   git log --oneline HEAD..Upstream/main
   ```
2. **合并上游代码到 `main`**：
   ```sh
   git merge Upstream/main
   ```
   - 遇到冲突时，优先参照上方台账中的「冲突处理原则」解决。
   - 若上游更新了 `mygo.json` 中的版本号（例如从 `2.1.35` 升至 `2.1.36`），请以新的上游版本号作为前缀。
3. **运行测试验证**：
   ```sh
   go test ./internal/...
   ```
   （如修改涉及根目录 UI/App 代码，同步执行 `go test ./...`）
4. **更新版本号、台账并打 Tag**：
   - 将 `mygo.json` 中的 `"version"` 设为 `<新上游版本>-patch.<YYYYMMDDHH>`；
   - 在本文件「仓库与版本基线」更新 `当前上游同步基线` commit 与版本，并在台账中登记新增改动或同步记录；
   - 提交变更并创建对应 Tag：
     ```sh
     git commit -am "Sync upstream and bump version to <version>"
     git tag v<version>
     ```
5. **（如需）推送到个人仓库**：
   ```sh
   git push origin main
   git push origin v<version>
   ```
