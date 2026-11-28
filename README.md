# Obsidian-Lite

一个轻量、离线、专注于本地阅读与写作的 Markdown 桌面应用。

Obsidian-Lite 使用 Go、Wails 3.1.0 与 Vue 3 构建，将原生文件系统能力与现代 Markdown 编辑体验组合在一个简洁的无边框窗口中。应用无需账号和网络服务，文档直接从本地读取并保存，适合日常笔记、项目文档、技术文章和代码片段预览。

> [!IMPORTANT]
> Obsidian-Lite 是独立项目，与 Obsidian 官方没有隶属关系。Obsidian 名称与标志归其权利人所有。

## 应用截图

### Markdown 阅读与章节导航

![Obsidian-Lite Markdown 预览、代码高亮与章节目录](./output/playwright/obsidian-lite-overview.png)

### 外观与快捷键设置

![Obsidian-Lite 外观和快捷键设置](./output/playwright/obsidian-lite-settings.png)

### 实时编辑和预览

![Obsidian-Lite 实时编辑和预览](./output/playwright/obsidian-lite-live.png)

## 功能特性

### 本地文件与工作区

- 新建、打开、编辑和保存本地 Markdown 文件。
- 支持 `.md`、`.markdown` 和 `.mdx` 文件，单个文件最大 8 MB。
- 可直接打开文件夹，通过左侧文件树浏览其中的 Markdown 文档。
- 文件树自动隐藏点目录、`node_modules` 和 `vendor`，并优先显示文件夹。
- 支持通过命令行参数或 Windows 文件关联直接载入 Markdown 文件。
- 关闭文件夹不会关闭已打开的文档标签，便于继续处理当前内容。

### 多文档编辑

- 使用标签页同时打开多个文档，重复打开同一文件时自动定位到已有标签。
- 当前文档存在未保存修改时显示状态标记。
- 关闭未保存的标签页前会要求确认，避免误丢内容。
- 新建文档后自动进入源码模式，完成编辑即可保存到本地。

### 三种阅读与写作视图

- **源码模式**：基于 CodeMirror 6 的 Markdown 编辑器，提供行号、当前行高亮、自动换行和语法解析。
- **预览模式**：以排版后的文档形式专注阅读。
- **实时分栏**：编辑器与预览区并排显示，内容修改后即时渲染。
- 分栏模式支持编辑区与预览区双向滚动同步；切换回分栏时会尽量保持当前阅读位置。
- 小尺寸窗口下分栏自动改为上下布局，文件栏以浮层形式显示。

### Markdown 渲染

- 支持标题、段落、引用、链接、列表、任务列表、表格、删除线和自动链接识别。
- 支持 SVG、PNG、APNG、JPG/JPEG/JFIF、GIF、WebP、BMP、ICO 和 AVIF 图片。本地相对路径以当前文档目录为起点，工作区内的文档也可引用工作区根目录下的图片。单张本地图片最大 20 MiB。
- 支持 `![描述](./assets/diagram.svg)`、引用式图片、HTML `<img>`，以及 Obsidian 图片嵌入语法 `![[assets/diagram.svg|480]]`。
- 支持 `js`、`css`、`ts`、`html`、`json`、`python`、`shell`、`sql` 等语言的围栏代码块，使用 Highlight.js 进行语法高亮。
- 代码块带有语言标记、行号与一键复制按钮。
- 支持使用 `mermaid` 围栏代码块渲染流程图、时序图等图表，并自动适配明暗主题。
- 自动从标题生成右侧章节目录，点击即可定位到对应段落。
- 预览中的内部链接按当前文档目录打开本地 Markdown 文件，支持相对路径、省略扩展名和标题锚点；重复打开会复用已有标签页，找不到文件时在应用内提示。
- 自动处理 Front Matter、缩进内容和较宽表格，表格可横向滚动。
- 允许文档内 HTML，同时使用 DOMPurify 清理渲染结果；外部链接通过系统浏览器打开并添加安全属性。

### 高效编辑

- 支持粗体、斜体、链接、行内代码、标题、有序列表、无序列表和代码块快捷编辑。
- 内置查找与替换、撤销、重做、Tab 缩进及选择内容匹配高亮。
- 编辑区与阅读区均适配亮色和暗色主题。
- 状态提示会反馈读取、保存、新建和错误信息。

### 个性化与专注模式

- 主题可选择跟随系统、亮色或暗色，也可从工具栏快速切换。
- 自动读取系统字体，支持统一调整界面、阅读区和编辑器字体。
- 字体大小可在 12–24 px 之间调整。
- 可控制无文档时是否显示欢迎内容。
- Zen 模式会临时收起文件栏与章节目录，再次切换时恢复此前状态。
- 文件栏、章节目录、视图切换和常用操作均提供键盘入口。

### 可配置快捷键

- 文件、视图和 Markdown 编辑操作的快捷键都可在设置中重新录入。
- 保存前会校验快捷键格式和冲突，避免多个操作占用同一组合键。
- 支持一键恢复默认设置；设置保存在用户目录，升级或重新安装后仍会保留。

## 默认快捷键

| 操作 | 快捷键 | 操作 | 快捷键 |
| --- | --- | --- | --- |
| 新建 Markdown | `Ctrl+N` | 打开文件 | `Ctrl+O` |
| 打开文件夹 | `Ctrl+Shift+O` | 保存当前文件 | `Ctrl+S` |
| 关闭当前文件 | `Ctrl+W` | 打开设置 | `Ctrl+,` |
| 快捷键面板 | `F1` | Zen 模式 | `F11` |
| 源码模式 | `Ctrl+1` | 预览模式 | `Ctrl+2` |
| 实时分栏 | `Ctrl+3` | 切换文件栏 | `Ctrl+Backslash` |
| 切换章节目录 | `Ctrl+Shift+Backslash` | 查找与替换 | `Ctrl+F` |
| 粗体 | `Ctrl+B` | 斜体 | `Ctrl+I` |
| 插入链接 | `Ctrl+K` | 行内代码 | `Ctrl+Backtick` |
| 一级/二级/三级标题 | `Ctrl+Alt+1/2/3` | 代码块 | `Ctrl+Shift+K` |
| 有序列表 | `Ctrl+Shift+7` | 无序列表 | `Ctrl+Shift+8` |
| 撤销 | `Ctrl+Z` | 重做 | `Ctrl+Y` |

## 快速上手

1. 启动应用后，点击工具栏中的“打开文件”读取单个 Markdown 文档，或点击“打开文件夹”建立工作区。
2. 使用顶部标签页在多个文档之间切换，并通过“源码 / 预览 / 实时”选择当前视图。
3. 打开文件夹后，可用左侧文件树选择文档；预览模式下可用右侧章节目录快速跳转。
4. 编辑完成后按 `Ctrl+S` 保存。标签名称旁的圆点表示当前内容尚未保存。
5. 点击工具栏中的设置按钮调整主题、字体、欢迎页和快捷键。

## 技术栈

| 层级 | 技术 | 用途 |
| --- | --- | --- |
| 桌面运行时 | Go 1.26.0、Wails 3.1.0 | 原生窗口、文件对话框、文件系统和前后端桥接 |
| 前端 | Vue 3、TypeScript、Vite | 界面与工作区状态管理 |
| 编辑器 | CodeMirror 6 | Markdown 编辑、查找替换与快捷编辑 |
| Markdown | markdown-it | Markdown 解析与 HTML 渲染 |
| 代码高亮 | Highlight.js | 围栏代码块语法高亮 |
| 图表渲染 | Mermaid | 在预览区渲染 Mermaid 围栏代码块 |
| 内容安全 | DOMPurify | 清理预览区 HTML |
| 图标 | Lucide Vue Next | 应用界面图标 |
| 安装包 | NSIS | Windows 当前用户安装、卸载和文件关联 |

所有前端资源在 Release 构建时嵌入可执行文件，运行应用不需要单独部署 Web 服务。

## 项目结构

```text
.
├─ app.go                    # 文件操作、文件树与窗口接口
├─ settings.go               # 设置读取、校验与持久化
├─ main.go                   # Wails 应用入口
├─ Taskfile.yml              # 开发、构建与打包任务
├─ build/
│  ├─ config.yml             # Wails 开发模式配置
│  └─ windows/               # Windows 图标、清单和产品信息
├─ frontend/
│  ├─ bindings/              # Wails 生成的 TypeScript 绑定
│  ├─ src/components/        # 工具栏、编辑器、预览、侧栏和对话框
│  ├─ src/composables/       # Markdown 工作区状态与业务流程
│  ├─ src/services/          # Wails 前后端调用封装
│  └─ src/utils/             # Markdown 渲染与内容清理
├─ installer/                # NSIS 安装器脚本和资源
└─ scripts/build-installer.ps1
```

## 本地开发

### 环境要求

- Go 1.26.0 或更新版本
- Node.js 24、pnpm 11.9.0（与发布工作流一致）
- Wails CLI 3.1.0（与 Go 模块及 `@wailsio/runtime` 版本一致）
- Windows WebView2 Runtime（Windows 开发与运行）

安装 Wails CLI：

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

在仓库根目录启动开发模式：

```bash
wails3 dev
```

`wails3 dev` 通过 `Taskfile.yml` 安装锁定的前端依赖并生成绑定，再启动 Vite 与桌面应用。前端修改由 Vite 热更新，Go 修改会重新构建并启动应用。开发模式默认使用端口 `9245`，可用 `wails3 dev -port 34115` 指定其他端口。

如需单独检查前端：

```bash
cd frontend
pnpm install
pnpm run type:check
pnpm run test:links
pnpm run build
```

## 构建应用

在仓库根目录执行：

```bash
wails3 build
```

默认产物位于 `build/bin/`。Windows 可执行文件为 `build/bin/Obsidian-Lite.exe`。Release 构建会重新生成 Go 服务绑定、构建前端，并将 `frontend/dist` 嵌入桌面可执行文件。

## GitHub Releases 自动打包

GitHub Actions 的 **Release Windows x64** 工作流会运行测试、构建 NSIS 安装包，并将 `Wails-Obsidian-Lite_<version>_windows-x64-setup.exe` 发布到仓库的 **Releases**。发布由版本标签推送或手动运行触发。

指定版本时，将 `vX.Y.Z` 标签指向包含发布工作流的目标提交并推送标签，例如：

```powershell
git tag v1.0.2
git push origin v1.0.2
```

首次将工作流合入默认分支后，可在 **Actions → Release Windows x64 → Run workflow** 选择要发布的分支。填写 `tag` 可指定版本，GitHub 会在构建成功后为对应提交创建标签并发布。留空时，工作流优先复用该提交上符合条件的版本标签。需要创建新版本时，将 `build/windows/info.json` 的基准版本与已有稳定标签中的最高版本比较，按较高版本递增补丁号。

恢复已有标签的发布时，在 **Run workflow** 中选择 `master` 并填写原标签。安装包使用原标签指向的源码，发布作业使用所选分支中的工作流。

发布版本会写入应用“关于”窗口、Windows 版本资源、NSIS 安装包和发布文件名。本地构建使用 `build/windows/info.json` 中的应用基准版本 `1.0.1`。

## 构建 Windows 安装包

准备好上述开发环境和 NSIS，并确保 `makensis.exe` 已加入 `PATH`，然后在仓库根目录执行：

```powershell
.\scripts\build-installer.ps1
```

也可执行 `wails3 package` 调用同一打包流程。

安装包输出到：

```text
artifacts\installer\Obsidian-Lite-win-x64.exe
```

如果 `build\bin\Obsidian-Lite.exe` 已是要打包的 Windows x64 Release，可跳过应用构建：

```powershell
.\scripts\build-installer.ps1 -SkipBuild
```

安装程序具有以下特性：

- 按当前用户安装到 `%LOCALAPPDATA%\Programs\Obsidian-Lite`，无需管理员权限。
- 重复安装时先静默卸载旧版本，并创建桌面与开始菜单快捷方式。
- 安装时可选择关联 `.md` 文件，双击文档即可直接载入应用。
- 卸载时恢复安装前记录的文件关联。

## 设置文件

应用设置保存在：

```text
%AppData%\Obsidian-Lite\settings.ini
```

设置文件独立于安装目录，包含主题、字体、字号、欢迎页开关与全部快捷键配置。升级、覆盖安装或重新安装应用时会继续保留。

## 当前边界

- 应用定位为本地 Markdown 工作台，不包含云同步、账号体系或团队协作服务。
- 文件夹工作区只展示 Markdown 文档，不作为通用文件管理器使用。
- 当前 Windows 安装脚本生成 `windows/amd64` 安装包。
