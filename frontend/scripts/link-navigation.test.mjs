import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'
import { objectNames, setTransport } from '@wailsio/runtime'
import MarkdownIt from 'markdown-it'
import { compileScript, parse } from 'vue/compiler-sfc'
import ts from 'typescript'
import { createServer } from 'vite'

// Use the existing Vite/TypeScript pipeline; no separate test runtime is needed.
const server = await createServer({
  appType: 'custom',
  server: { middlewareMode: true, watch: null },
  optimizeDeps: { noDiscovery: true, include: [] },
})
after(() => server.close())
const { isExternalLink, parseInternalLink } = await server.ssrLoadModule('/src/utils/links.ts')
const { enableMarkdownImageEmbeds, localImageReference } = await server.ssrLoadModule('/src/utils/markdownImages.ts')

test('only URLs with an external scheme or host open outside the workspace', () => {
  for (const href of ['https://example.com/a.md', 'http://example.com', '//example.com/a.md', 'mailto:reader@example.com', 'tel:123']) {
    assert.equal(isExternalLink(href), true, href)
  }
  for (const href of ['next.md', '../notes/中文%20笔记.md', '/notes/a.md', '#标题', 'C:/notes/a.md', 'C:\\notes\\a.md', 'file:///C:/notes/a.md']) {
    assert.equal(isExternalLink(href), false, href)
  }
})

test('separates file paths and decoded anchors without changing encoded filenames', () => {
  assert.deepEqual(parseInternalLink('../中文%20笔记.md?view=1#章节%20一'), { path: '../中文%20笔记.md', fragment: '章节 一' })
  assert.deepEqual(parseInternalLink('a%23b%3Fc.md'), { path: 'a%23b%3Fc.md', fragment: null })
  assert.deepEqual(parseInternalLink('#'), { path: '', fragment: '' })
  assert.deepEqual(parseInternalLink('#100%'), { path: '', fragment: '100%' })
})

test('locates encoded Windows image paths and parses Obsidian image embeds outside code spans', () => {
  const md = new MarkdownIt()
  enableMarkdownImageEmbeds(md)
  assert.deepEqual(localImageReference(md.normalizeLink(String.raw`C:\docs\images\chart.svg#view`)), {
    path: 'C:%5Cdocs%5Cimages%5Cchart.svg', fragment: '#view',
  })
  assert.deepEqual(localImageReference('file:///C:/docs/a%23b.svg#view'), {
    path: 'file:///C:/docs/a%23b.svg', fragment: '#view',
  })
  assert.equal(localImageReference('file://example.invalid/image.svg'), null)
  assert.equal(localImageReference('https://example.invalid/image.svg'), null)
  assert.match(md.render('![[assets/图 表.svg|320x180]]'), /<img src="assets\/[^"]+\.svg" alt="图 表\.svg" width="320" height="180">/)
  assert.match(md.render('`![[assets/chart.svg]]`'), /<code>!\[\[assets\/chart\.svg\]\]<\/code>/)
  assert.match(md.render('![[document.md]]'), /!\[\[document\.md\]\]/)
})

test('preview consumes local link clicks using the authored href, including nested content and middle clicks', async () => {
  const source = await readFile(new URL('../src/components/PreviewPane.vue', import.meta.url), 'utf8')
  const script = compileScript(parse(source).descriptor, { id: 'preview-link-test' })
  const compiled = ts.transpileModule(script.content, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 } }).outputText
  const componentModule = { exports: {} }
  const vue = {
    defineComponent: (component) => component,
    ref: (value) => ({ value }),
    useTemplateRef: () => ({ value: null }),
    nextTick: () => Promise.resolve(),
    watch() {},
    onBeforeUnmount() {},
  }
  new Function('require', 'exports', compiled)((name) => {
    if (name === '@/composables/useMarkdownImages') return { useMarkdownImages() {} }
    assert.equal(name, 'vue')
    return vue
  }, componentModule.exports)
  const events = []
  const state = componentModule.exports.default.setup(
    { html: '', fileName: 'start.md', filePath: '', folderPath: '', lineCount: 1, theme: 'light' },
    { expose() {}, emit: (...args) => events.push(args) },
  )
  const previousElement = globalThis.Element
  globalThis.Element = class {
    closest(selector) {
      assert.equal(selector, 'a[href]')
      return {
        href: 'http://wails.localhost/next.md',
        getAttribute: () => '../next.md#details',
      }
    }
  }
  try {
    for (const [type, button] of [['click', 0], ['auxclick', 1]]) {
      let prevented = false
      await state.handlePreviewClick({ target: new Element(), type, button, preventDefault: () => { prevented = true } })
      assert.equal(prevented, true)
      assert.deepEqual(events.at(-1), ['openLink', '../next.md#details'])
    }
    const eventCount = events.length
    await state.handlePreviewClick({ target: new Element(), type: 'auxclick', button: 2, preventDefault: () => assert.fail('right click was consumed') })
    assert.equal(events.length, eventCount)
  } finally {
    globalThis.Element = previousElement
  }
})

test('workspace navigation resolves local files and reuses unsaved tabs without opening a browser', async () => {
  const openedUrls = []
  const resolutions = []
  const reads = []
  const files = new Map([
    ['C:/notes/start.md', '# Start'],
    ['C:/notes/中文 笔记.md', '# 章节 一'],
  ])
  const previousMatchMedia = globalThis.matchMedia
  globalThis.matchMedia = () => ({ matches: false, addEventListener() {} })
  const bindings = new Map([
    [bindingID('ReadMarkdownFile'), (path) => {
      reads.push(path)
      return { path, name: path.split('/').at(-1), content: files.get(path) }
    }],
    [bindingID('ResolveMarkdownLink'), (source, target) => {
      resolutions.push({ source, target })
      if (target === 'missing.md') throw new Error('找不到链接对应的 Markdown 文件')
      return 'C:/notes/中文 笔记.md'
    }],
  ])
  setTransport({
    async call(object, method, _windowName, args) {
      if (object === objectNames.Browser && method === 0) {
        openedUrls.push(args.url)
        return
      }
      assert.equal(object, objectNames.Call)
      const binding = bindings.get(args.methodID)
      assert.ok(binding, `Unexpected Wails binding ID ${args.methodID}`)
      return binding(...args.args)
    },
  })
  try {
    const { useMarkdownWorkspace } = await server.ssrLoadModule('/src/composables/useMarkdownWorkspace.ts')
    const workspace = useMarkdownWorkspace()
    await workspace.selectFile('C:/notes/start.md')
    assert.equal(await workspace.openLink('./中文%20笔记.md#章节%20一'), '章节 一')
    assert.deepEqual(resolutions[0], { source: 'C:/notes/start.md', target: './中文%20笔记.md' })
    assert.equal(workspace.currentFile.value.path, 'C:/notes/中文 笔记.md')

    workspace.updateContent('# Unsaved edits')
    await workspace.selectFile('C:/notes/start.md')
    await workspace.openLink('./中文%20笔记.md')
    assert.equal(workspace.content.value, '# Unsaved edits')
    assert.equal(workspace.isDirty.value, true)
    assert.equal(workspace.tabs.value.length, 2)
    assert.equal(reads.length, 2)

    const resolutionCount = resolutions.length
    assert.equal(await workspace.openLink('#章节%20一'), '章节 一')
    assert.equal(resolutions.length, resolutionCount)
    assert.equal(await workspace.openLink('missing.md'), undefined)
    assert.match(workspace.error.value, /找不到/)
    assert.equal(workspace.content.value, '# Unsaved edits')
    assert.equal(openedUrls.length, 0)

    await workspace.openLink('https://example.com/doc.md')
    await workspace.openLink('//example.com/doc.md')
    assert.deepEqual(openedUrls, ['https://example.com/doc.md', 'https://example.com/doc.md'])
    assert.equal(resolutions.length, resolutionCount + 1)
  } finally {
    setTransport(null)
    globalThis.matchMedia = previousMatchMedia
  }
})

// Wails uses the FNV-1a checksum of a bound method's qualified name.
function bindingID(method) {
  let hash = 0x811c9dc5
  for (const byte of new TextEncoder().encode(`main.App.${method}`)) {
    hash = Math.imul(hash ^ byte, 0x01000193)
  }
  return hash >>> 0
}
