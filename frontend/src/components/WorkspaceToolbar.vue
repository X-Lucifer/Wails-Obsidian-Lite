<script setup lang="ts">
import { CircleHelp, Columns2, FileCode2, FilePlus2, FileText, FileX2, Focus, FolderOpen, FolderX, Keyboard, Menu, Moon, PanelRight, Save, Settings, Sun } from 'lucide-vue-next'
import type { ThemeMode, ViewMode } from '@/types'

const props = defineProps<{
  mode: ViewMode
  theme: ThemeMode
  canSave: boolean
  busy: boolean
  sidebarOpen: boolean
  outlineOpen: boolean
  zenMode: boolean
  canCloseFile: boolean
  hasFolder: boolean
  shortcuts: Record<string, string>
}>()

const emit = defineEmits<{
  newFile: []
  openFile: []
  openFolder: []
  save: []
  changeMode: [mode: ViewMode]
  toggleTheme: []
  toggleSidebar: []
  toggleOutline: []
  toggleZen: []
  closeFile: []
  closeFolder: []
  showShortcuts: []
  showAbout: []
  showSettings: []
}>()

const modes: Array<{ value: ViewMode; label: string; shortcut: string; icon: typeof FileCode2 }> = [
  { value: 'source', label: '源码', shortcut: 'viewSource', icon: FileCode2 },
  { value: 'preview', label: '预览', shortcut: 'viewPreview', icon: FileText },
  { value: 'split', label: '实时', shortcut: 'viewSplit', icon: Columns2 },
]
</script>

<template>
  <nav class="toolbar" aria-label="文档工具栏">
    <div class="toolbar-group">
      <button class="icon-button" :class="{ active: props.sidebarOpen }" :disabled="!props.hasFolder" aria-label="展开或收起文件栏" :title="`文件栏 ${props.shortcuts.toggleSidebar}`" @click="emit('toggleSidebar')"><Menu :size="18" /></button>
      <span class="divider" />
      <button class="icon-button" :disabled="props.busy" aria-label="新建 Markdown" :title="`新建 Markdown ${props.shortcuts.newFile}`" @click="emit('newFile')"><FilePlus2 :size="17" /></button>
      <button class="icon-button" :disabled="props.busy" aria-label="打开文件" :title="`打开文件 ${props.shortcuts.openFile}`" @click="emit('openFile')"><FileText :size="17" /></button>
      <button class="icon-button" :disabled="props.busy" aria-label="打开文件夹" :title="`打开文件夹 ${props.shortcuts.openFolder}`" @click="emit('openFolder')"><FolderOpen :size="17" /></button>
      <button class="icon-button" :disabled="!props.canCloseFile || props.busy" aria-label="关闭当前文件" :title="`关闭当前文件 ${props.shortcuts.closeFile}`" @click="emit('closeFile')"><FileX2 :size="17" /></button>
      <button class="icon-button folder-close-action" :disabled="!props.hasFolder || props.busy" aria-label="关闭当前文件夹" title="关闭当前文件夹" @click="emit('closeFolder')"><FolderX :size="17" /></button>
      <button class="icon-button" :disabled="!props.canSave || props.busy" aria-label="保存文件" :title="`保存 ${props.shortcuts.save}`" @click="emit('save')"><Save :size="17" /></button>
    </div>

    <div class="view-switcher" aria-label="查看模式">
      <button v-for="item in modes" :key="item.value" class="mode-button" :class="{ active: props.mode === item.value }" :aria-pressed="props.mode === item.value" :title="`${item.label} ${props.shortcuts[item.shortcut]}`" @click="emit('changeMode', item.value)">
        <component :is="item.icon" :size="15" />
        <span>{{ item.label }}</span>
      </button>
    </div>

    <div class="toolbar-group toolbar-group--end">
      <button class="icon-button" :class="{ active: props.zenMode }" :aria-pressed="props.zenMode" aria-label="切换 Zen 模式" :title="`Zen 模式 ${props.shortcuts.toggleZen}，按 Esc 退出`" @click="emit('toggleZen')"><Focus :size="17" /></button>
      <button class="icon-button" :class="{ active: props.outlineOpen }" aria-label="展开或收起章节目录" :title="`章节目录 ${props.shortcuts.toggleOutline}`" @click="emit('toggleOutline')"><PanelRight :size="17" /></button>
      <button class="icon-button" aria-label="设置" :title="`设置 ${props.shortcuts.openSettings}`" @click="emit('showSettings')"><Settings :size="17" /></button>
      <button class="icon-button" aria-label="查看键盘快捷键" :title="`快捷键 ${props.shortcuts.showShortcuts}`" @click="emit('showShortcuts')"><Keyboard :size="17" /></button>
      <button class="icon-button" aria-label="关于 Obsidian-Lite" title="关于" @click="emit('showAbout')"><CircleHelp :size="17" /></button>
      <button class="icon-button" :aria-label="props.theme === 'dark' ? '切换亮色主题' : '切换暗色主题'" @click="emit('toggleTheme')">
        <Sun v-if="props.theme === 'dark'" :size="17" />
        <Moon v-else :size="17" />
      </button>
    </div>
  </nav>
</template>

<style scoped>
.toolbar { height: 54px; display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; gap: 1rem; padding: 0 .75rem; background: var(--surface-chrome); border-bottom: 1px solid var(--border-default); }
.toolbar-group { display: flex; align-items: center; gap: .25rem; min-width: 0; }
.toolbar-group--end { justify-content: flex-end; }
.divider { width: 1px; height: 20px; margin: 0 .35rem; background: var(--border-default); }
.icon-button, .mode-button { border: 0; color: var(--text-secondary); background: transparent; transition: color .16s ease, background-color .16s ease, transform .16s ease; }
.icon-button { width: 34px; height: 34px; display: grid; place-items: center; border-radius: var(--radius-sm); }
.icon-button:hover:not(:disabled) { color: var(--text-primary); background: var(--surface-hover); }
.icon-button.active { color: var(--accent-strong); background: var(--accent-soft); }
.icon-button:disabled { opacity: .38; cursor: not-allowed; }
.view-switcher { display: flex; align-items: center; padding: 3px; border: 1px solid var(--border-default); border-radius: var(--radius-md); background: var(--surface-sunken); }
.mode-button { height: 30px; display: inline-flex; align-items: center; gap: .4rem; padding: 0 .7rem; border-radius: 6px; font-size: .74rem; }
.mode-button.active { color: var(--accent-strong); background: var(--surface-raised); box-shadow: var(--shadow-xs); }
@media (max-width: 620px) { .folder-close-action, .divider, .mode-button span { display: none; } .mode-button { padding: 0 .6rem; } .toolbar { gap: .35rem; padding: 0 .4rem; } }
</style>
