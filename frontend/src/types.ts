export interface FileNode {
  name: string
  path: string
  isDir: boolean
  children?: readonly FileNode[] | null
}

export interface OpenedFile {
  name: string
  path: string
  content: string
}

export interface DocumentTab {
  id: string
  name: string
  path: string
  dirty: boolean
  closeable: boolean
}

export type ThemePreference = 'system' | 'light' | 'dark'

export interface AppSettings {
  fontFamily: string
  fontSize: number
  theme: ThemePreference
  showWelcome: boolean
  shortcuts: Record<string, string>
}

export interface HeadingItem {
  id: string
  text: string
  level: number
}

export interface ScrollSyncPosition {
  line: number
  ratio: number
}

export type ViewMode = 'source' | 'preview' | 'split'
export type ThemeMode = 'light' | 'dark'
