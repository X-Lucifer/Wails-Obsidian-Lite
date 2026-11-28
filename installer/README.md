# Obsidian-Lite Windows Installer

从仓库根目录执行以下命令即可构建 Windows x64 Release 并生成 NSIS 安装包：

```powershell
.\scripts\build-installer.ps1
```

也可执行 `wails3 package` 调用同一脚本。

生成的安装包位于：

```text
artifacts\installer\Obsidian-Lite-win-x64.exe
```

## 环境要求

- Go 1.26.0 或更新版本与 Wails CLI 3.1.0
- Node.js 24 和 pnpm 11.9.0
- NSIS（`makensis.exe` 需要在 `PATH` 中）

脚本默认执行 `windows/amd64` Release 构建，安装器从可执行文件的 Windows 资源读取产品名和版本号。本地构建的应用基准版本为 `1.0.1`，GitHub Releases 的安装包使用发布标签中的版本。

如果 `build\bin\Obsidian-Lite.exe` 已是要打包的 Release，可跳过应用构建：

```powershell
.\scripts\build-installer.ps1 -SkipBuild
```

安装程序按当前用户安装到 `%LOCALAPPDATA%\Programs\Obsidian-Lite`，无需管理员权限；
重复安装时会先静默卸载旧版本，并创建桌面与开始菜单快捷方式。

安装时可选择关联 `.md` 文件。启用后 Markdown 文件会使用 Obsidian-Lite 图标，
双击文件会直接启动应用并载入该文件；卸载时会恢复安装前记录的关联。

Windows“应用和功能”或控制面板卸载信息包含产品名称、产品版本、发布者、
帮助链接、支持链接和更新链接。
