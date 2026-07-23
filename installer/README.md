# Obsidian-Lite Windows Installer

从仓库根目录执行以下命令即可完成 Wails Release 构建和 NSIS 安装包生成：

```powershell
.\scripts\build-installer.ps1
```

生成的安装包位于：

```text
artifacts\installer\Obsidian-Lite-win-x64.exe
```

## 环境要求

- Go 和 Wails CLI
- pnpm
- NSIS（`makensis.exe` 需要在 `PATH` 中）

脚本默认执行干净的 `windows/amd64` Wails 构建。如果已经存在最新的
`build\bin\Obsidian-Lite.exe`，可跳过应用构建：

```powershell
.\scripts\build-installer.ps1 -SkipBuild
```

安装程序按当前用户安装到 `%LOCALAPPDATA%\Programs\Obsidian-Lite`，无需管理员权限；
重复安装时会先静默卸载旧版本，并创建桌面与开始菜单快捷方式。

安装时可选择关联 `.md` 文件。启用后 Markdown 文件会使用 Obsidian-Lite 图标，
双击文件会直接启动应用并载入该文件；卸载时会恢复安装前记录的关联。

Windows“应用和功能”或控制面板卸载信息包含产品名称、产品版本、发布者、
帮助链接、支持链接和更新链接。
