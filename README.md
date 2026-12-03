# 工作手记 · Worklog

本地运行的日常工作进度记录工具，使用 [MyGo](https://github.com/egoist/mygo) 原生 Go UI。启动后直接显示桌面窗口，项目、Markdown 记录和图片保存在自己选择的文件夹中。

在 [Releases](https://github.com/UMR731x/worklog/releases) 下载 `windows-x86_64.exe`、`linux-x86_64.bin` 或源码 ZIP。Linux 下载后先运行 `chmod +x linux-x86_64.bin`，再运行 `./linux-x86_64.bin`。

![工作手记原生界面，图中为演示项目](docs/screenshot.png)

## 使用

- **Windows x64**：双击可执行文件即可打开桌面窗口，无需安装 Go、Node.js、WebView2 或数据库。
- **Linux x64**：在桌面会话中运行可执行文件，需要 GTK 3 运行库。Debian / Ubuntu 安装 `libgtk-3-0`（部分版本为 `libgtk-3-0t64`），Arch Linux 安装 `gtk3`。
- 程序目录需可写，首次启动会在可执行文件旁创建 `data/`。在「设置」中可浏览文件夹或填写完整路径，切换工作目录。
- 启动后显示系统托盘图标，菜单中的「打开工作手记」可显示并聚焦窗口；「彻底退出」会先保存编辑，再关闭程序并移除图标。
- 点击窗口标题栏的关闭按钮、界面右上角的电源按钮，或托盘菜单中的「彻底退出」，都会先保存编辑并彻底退出。保存失败时保留窗口和编辑内容并提示错误。

程序使用 MyGo 原生控件和 Markdown 渲染器，项目编辑可离线使用，无需本机 HTTP 服务或浏览器。Linux 托盘需要 `libayatana-appindicator3`（Debian / Ubuntu 包名为 `libayatana-appindicator3-1`）及支持 AppIndicator 的桌面；GNOME 可能需要启用对应的托盘扩展。Windows 图标可能收纳在任务栏的隐藏图标区域。

## 功能

- 项目创建、查找、删除，侧栏宽度可拖动调整。
- Doing 绿色、Done 红色、Pending 灰色状态灯，支持同时筛选多个状态。
- 按日期新增进度，同日多条自动命名为 `2026-11-24`、`2026-11-24 (2)` 等。
- 可在记录标题旁重命名或删除当前记录；操作前保存正文，删除时需要确认。重命名保持原来的记录顺序，删除单条记录保留项目共用的图片。
- 每条记录的标题下显示创建时间和最后修改时间，按本机时区显示到分钟；修改正文或名称会更新修改时间。旧记录没有历史时间时显示「未记录」，之后的修改会开始记录时间。
- 主编辑区的状态选择面板显示状态色点、中文说明和选中标记，可用方向键选择、Enter 确认或 Esc 关闭。
- Markdown 编辑、分栏和预览，支持任务列表、表格、代码块及图片。
- 点击记录标题旁的「导出 Markdown」按钮，通过系统保存对话框选择 `.md` 文件的保存位置，包含尚未自动保存的正文。图片链接原样保留，图片文件需另行复制。
- 图片可以选择文件、粘贴或拖入编辑区，保存到对应项目的 `sources/`。
- 停止输入 600 毫秒后自动保存，也可点击「保存」或按 `Ctrl+S` / `Cmd+S`。
- 切换项目、记录或工作目录前保存正文；保存失败时保留当前编辑并停止切换。
- 工作目录切换后展示新目录内容，原数据保持原位；目录选择在下次启动时恢复。
- 在设置中选择日间、夜间或跟随系统。主题立即生效，保存在程序目录的 `settings.json` 中；重启或切换工作目录后仍然保留。
- 图标用于窗口、任务栏、系统托盘及 Windows 可执行文件。

## 软件更新

右下角「软件更新」每天首次启动时自动检查 [GitHub 正式 Release](https://github.com/UMR731x/worklog/releases/latest)，也可手动检查。检查请求最多等待 15 秒，失败会显示在更新窗口中，正常编辑不受影响。检查日期缓存在程序目录的 `.worklog-update.json`。

发现新版本后，点击「下载并更新」：先保存当前编辑，再下载当前平台的 `windows-x86_64.exe` 或 `linux-x86_64.bin`，替换当前程序、重启并删除旧程序文件。更新保留项目、图片、主题和目录设置。下载失败或替换失败时保留或恢复当前程序；安装期间暂停编辑，完成后显示新版窗口。

本地构建默认版本为 `v0.5.0-dev`。更新只安装版本号更高的正式版，不会降级；测试版可以升级到同版本号的正式版，例如从 `v0.5.0-dev` 升级至 `v0.5.0`。

## 数据保存

按已确认的方案采用 **每项目一个 JSON**。第一版适用于个人本机记录，不引入数据库服务、账号或云同步。同一工作目录应由一个程序实例使用；当前没有跨进程、跨设备的编辑冲突合并。

```text
worklog.exe
settings.json                  # 保存所选目录和主题
.worklog-update.json            # 软件更新检查缓存
data/
  <项目 ID>/
    project.json
    sources/
      <图片 ID>.png
```

项目名保存在 JSON 中，目录使用独立 ID，因此中文、空格及项目名中的 `/` 等字符不会变成文件路径。

```json
{
  "name": "产品体验优化",
  "status": "Doing",
  "entries": {
    "2026-11-24": "## 今日进展\n完成工作台设计。\n\n![界面](sources/图片ID.png)",
    "2026-11-24 (2)": "下午补充接口联调记录。"
  },
  "entryMetadata": {
    "2026-11-24": {
      "name": "完成工作台设计",
      "createdAt": "2026-11-24T09:30:00+08:00",
      "updatedAt": "2026-11-24T14:15:00+08:00"
    }
  }
}
```

`entries` 保留原来的「记录键 → Markdown 正文」格式，`entryMetadata` 可选，保存对应记录的显示名称和时间。读取旧项目不会自动改写文件或推测历史时间。

保存 JSON 时先写入同目录的临时文件并刷新，再替换原文件，以减少直接截断旧文件造成的数据丢失。异常 JSON 会显示读取提示，原文件保留，其他项目仍可使用。应用不会自动修复或覆盖损坏的项目。

备份时退出程序并复制整个工作目录。迁移单个项目时复制完整的项目 ID 文件夹，包含 JSON 和 `sources/`。如果修改 `settings.json`，其中的相对路径以可执行文件所在目录为基准；设置界面保存的是完整路径。

## 从源码构建

需要 **Go 1.27.3 或更新版本**。首次构建下载锁定的 MyGo v0.11.1 及其依赖，无需前端构建工具、C 编译器或额外数据库依赖。Linux 运行时需要上文列出的桌面运行库，交叉编译不需要安装这些库。

Linux / macOS 构建机：

```sh
sh build.sh
```

Windows PowerShell：

```powershell
.\build.ps1
```

两个脚本均生成：

```text
dist/windows-amd64/worklog.exe
dist/linux-amd64/worklog
```

Windows 使用 GUI 子系统构建，双击不会附带控制台窗口；启动失败时显示错误对话框。需要终端输出调试时，可以自行运行 `go build -buildvcs=false -o worklog.exe .`。

发布前，在 `docs/releases/<版本标签>.md` 编写并确认说明。Release 工作流仅手动触发：在 GitHub 的 Actions → Release → Run workflow 中选择 `main`，填写已存在的版本标签 `tag`。工作流从该标签构建，将标签通过 `VERSION` 写入程序，再发布两个可执行文件；GitHub 自动提供对应的源码 ZIP。推送分支或版本标签不会自动运行发布任务。同一版本选择 GitHub CLI 或该工作流发布一次，已发布的版本不再运行发布工作流。

图标源文件为 `web/icon.svg`，窗口与托盘使用 `assets/icon.png`，Windows 多尺寸图标为 `assets/worklog.ico`。`resources_windows_amd64.syso` 是图标生成的 Windows 资源，可用 `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico assets/worklog.ico -o resources_windows_amd64.syso` 重新生成。

开发时建议先编译再运行，使数据稳定保存在所构建程序旁。`go run .` 的可执行文件位于 Go 的临时目录，不适合保存实际工作记录。

## 验证

```sh
go test -buildvcs=false ./internal/desktop ./internal/workspace ./internal/update
go vet -buildvcs=false ./...
```

原生界面测试使用 MyGo `ui.Tester` 操作实际控件，覆盖编辑与自动保存、重命名与删除、状态选择、图片粘贴与撤销、拖入图片、视图切换、保存失败后的内容保留和导出，以及主题和目录设置。存储与更新测试继续覆盖旧 JSON 兼容、同日条目不覆盖、图片读写、异常 JSON 隔离、每日检查缓存、损坏下载、替换回退、子进程重启及旧文件删除。

## 代码结构

- `main.go`：程序启动、数据目录及更新交接。
- `internal/desktop/`：MyGo 原生窗口、编辑器、文件对话框、主题、托盘及更新界面。
- `internal/workspace/`：项目 JSON、图片、工作目录和设置的持久化。
- `internal/platform/`：Windows / Linux 启动错误提示。
- `internal/update/`：正式版本检查、下载、程序替换及重启交接。
- `assets/`：窗口、托盘和 Windows 程序图标。
- `internal/server/`、`web/`：保留的旧 WebUI 源码和测试，原生程序入口不再引用或启动它们。

v0.5.0 原生界面直接读取原有 `settings.json` 和项目 JSON，无需迁移数据库或移动工作目录。第三方依赖许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
