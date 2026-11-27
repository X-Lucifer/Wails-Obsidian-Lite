import type { AppSettings, ApplicationInfo, OpenedFile, OpenedFolder } from '@/types'
import { BrowserOpenURL } from '../../wailsjs/runtime'

function appMethod<T>(name: string, ...args: unknown[]): Promise<T> {
  const method = window.go?.main?.App?.[name]
  if (!method) {
    return Promise.reject(new Error('Wails 运行时尚未连接，请使用 wails dev 启动应用。'))
  }
  return method(...args) as Promise<T>
}

export const openMarkdownFile = () => appMethod<OpenedFile | null>('OpenMarkdownFile')
export const createMarkdownFile = (defaultDirectory: string) => appMethod<OpenedFile | null>('CreateMarkdownFile', defaultDirectory)
export const openMarkdownFolder = () => appMethod<OpenedFolder | null>('OpenMarkdownFolder')
export const readMarkdownFile = (path: string) => appMethod<OpenedFile>('ReadMarkdownFile', path)
export const readMarkdownImage = (sourcePath: string, target: string, workspaceRoot: string) => appMethod<string>('ReadMarkdownImage', sourcePath, target, workspaceRoot)
export const resolveMarkdownLink = (sourcePath: string, target: string) => appMethod<string>('ResolveMarkdownLink', sourcePath, target)
export const saveMarkdownFile = (path: string, content: string) => appMethod<void>('SaveMarkdownFile', path, content)
export const getApplicationInfo = () => appMethod<ApplicationInfo>('GetApplicationInfo')
export const getSystemFonts = () => appMethod<string[]>('GetSystemFonts')
export const getSettings = () => appMethod<AppSettings>('GetSettings')
export const getDefaultSettings = () => appMethod<AppSettings>('GetDefaultSettings')
export const saveSettings = (settings: AppSettings) => appMethod<AppSettings>('SaveSettings', settings)
export const getLaunchMarkdownFile = () => appMethod<OpenedFile | null>('GetLaunchMarkdownFile')
export const minimiseWindow = () => appMethod<void>('MinimiseWindow')
export const toggleMaximiseWindow = () => appMethod<void>('ToggleMaximiseWindow')
export const closeWindow = () => appMethod<void>('CloseWindow')
export const openExternalUrl = (url: string) => BrowserOpenURL(url)
