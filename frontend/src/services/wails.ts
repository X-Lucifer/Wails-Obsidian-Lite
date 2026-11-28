import { Application, Browser, Window } from '@wailsio/runtime'
import type { AppSettings, OpenedFile } from '@/types'
import * as App from '../../bindings/obsidian-lite/app'
import type { AppSettings as BoundAppSettings } from '../../bindings/obsidian-lite/models'

function toAppSettings(settings: BoundAppSettings): AppSettings {
  const { theme, shortcuts } = settings
  return {
    ...settings,
    theme: theme === 'light' || theme === 'dark' ? theme : 'system',
    shortcuts: Object.fromEntries(
      Object.entries(shortcuts ?? {}).filter((entry): entry is [string, string] => entry[1] !== undefined),
    ),
  }
}

export const openMarkdownFile = App.OpenMarkdownFile
export const createMarkdownFile = App.CreateMarkdownFile
export const openMarkdownFolder = App.OpenMarkdownFolder

export async function readMarkdownFile(path: string): Promise<OpenedFile> {
  const file = await App.ReadMarkdownFile(path)
  if (!file) throw new Error('无法读取 Markdown 文件')
  return file
}

export const readMarkdownImage = App.ReadMarkdownImage
export const resolveMarkdownLink = App.ResolveMarkdownLink
export const saveMarkdownFile = App.SaveMarkdownFile
export const getApplicationInfo = App.GetApplicationInfo
export const getSystemFonts = async () => (await App.GetSystemFonts()) ?? []
export const getSettings = () => App.GetSettings().then(toAppSettings)
export const getDefaultSettings = () => App.GetDefaultSettings().then(toAppSettings)
export const saveSettings = (settings: AppSettings) => App.SaveSettings(settings).then(toAppSettings)
export const getLaunchMarkdownFile = App.GetLaunchMarkdownFile
export const minimiseWindow = () => Window.Minimise()
export const toggleMaximiseWindow = () => Window.ToggleMaximise()
export const closeWindow = () => Application.Quit()
export const openExternalUrl = Browser.OpenURL
