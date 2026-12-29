<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { marked } from 'marked'
import { Editor, rootCtx, defaultValueCtx } from '@milkdown/kit/core'
import { commonmark } from '@milkdown/kit/preset/commonmark'
import { gfm } from '@milkdown/kit/preset/gfm'
import { history } from '@milkdown/kit/plugin/history'
import { listener, listenerCtx } from '@milkdown/kit/plugin/listener'
import { replaceAll } from '@milkdown/kit/utils'
import { Events, Window } from '@wailsio/runtime'
import '@milkdown/kit/prose/view/style/prosemirror.css'
import * as Files from '../bindings/markpad/fileservice.js'

const content = ref('')
const path = ref('')
const dirty = ref(false)
const mode = ref<'edit' | 'preview'>('edit')
const status = ref('准备就绪')
const statusKind = ref<'info' | 'error'>('info')
const confirmState = ref<null | 'new' | 'close'>(null)
watch(confirmState, (v) => {
  if (v) nextTick(() => (document.querySelector('.modal-actions .btn') as HTMLElement | null)?.focus())
})

// #1 用户点窗口关闭：干净则直接关，脏则弹确认
Events.On('ask-close', () => {
  if (!dirty.value) Files.CloseNow()
  else confirmState.value = 'close'
})

function modalKey(e: KeyboardEvent) {
  if (e.key === 'Escape') { confirmState.value = null; return }
  if (e.key !== 'Tab') return
  const f = Array.from(document.querySelectorAll('.modal-actions .btn')) as HTMLElement[]
  const i = f.indexOf(document.activeElement as HTMLElement)
  e.preventDefault()
  const n = e.shiftKey ? (i <= 0 ? f.length - 1 : i - 1) : (i === f.length - 1 ? 0 : i + 1)
  f[n]?.focus()
}

async function confirmSave() {
  const action = confirmState.value
  await doSave()
  if (!dirty.value) {
    confirmState.value = null
    if (action === 'new') reset()
    else Files.CloseNow()
  }
}

function confirmDiscard() {
  const action = confirmState.value
  confirmState.value = null
  if (action === 'new') reset()
  else Files.CloseNow()
}
const editorEl = ref<HTMLDivElement | null>(null)
let editorInstance: Editor | null = null

const THEMES = [
  { id: 'warm', name: '暖纸' },
  { id: 'pure', name: '纯白' },
  { id: 'dark', name: '墨夜' },
  { id: 'green', name: '豆青' },
  { id: 'vsc-dark', name: 'VS Code 深' },
  { id: 'vsc-light', name: 'VS Code 浅' },
]
const theme = ref(localStorage.getItem('markpad-theme') || 'warm')
function applyTheme(id: string) {
  theme.value = id
  document.documentElement.dataset.theme = id
  localStorage.setItem('markpad-theme', id)
}
applyTheme(theme.value)

const WELCOME = `# MarkPad

一个开源、无干扰的 Markdown 编辑器。直接开始输入，或打开一个 .md 文件。

| 操作 | 快捷键 |
| --- | --- |
| 新建 | Cmd+N |
| 打开 | Cmd+O |
| 保存 | Cmd+S |
| 切换编辑/预览 | Cmd+/ |

> 支持标题、列表、**加粗**、*斜体*、\`行内代码\`、表格、引用与代码块。
> 内容列始终居中，目光不必来回移动。
`

marked.setOptions({ breaks: true })

content.value = WELCOME

// #8 性能：预览 HTML 防抖 150ms，避免每键全量重渲染
const html = ref('')
let htmlTimer: number | undefined
watch(content, () => {
  clearTimeout(htmlTimer)
  htmlTimer = window.setTimeout(() => {
    try { html.value = marked.parse(content.value) as string } catch { html.value = '' }
  }, 150)
})
html.value = marked.parse(content.value) as string

const name = computed(() => (path.value ? path.value.split('/').pop() : '未命名'))

// 窗口标题同步文件名与未保存状态（供系统/E2E 观测）
watch([path, dirty], () => {
  const t = `${path.value ? path.value.split('/').pop() : '未命名'}${dirty.value ? ' •' : ''} - MarkPad`
  Window.SetTitle(t).catch(() => {})
})

const stats = computed(() => {
  const t = content.value
  const cjk = (t.match(/[一-鿿぀-ヿ]/g) || []).length
  const latin = (t.replace(/[一-鿿぀-ヿ]/g, ' ').match(/[A-Za-z0-9_]+/g) || []).length
  return { words: cjk + latin, chars: t.length, lines: t ? t.split('\n').length : 0 }
})

// shortcut: replaceAll 触发的 markdownUpdated 异步到达（listener 有节流），loading 窗口 300ms 兜底 + md 相同则不标脏
let loading = false
function markDirty() {
  if (!loading) { dirty.value = true; flash('未保存') }
}

let flashTimer: number | undefined
function flash(msg: string, kind: 'info' | 'error' = 'info') {
  status.value = msg
  statusKind.value = kind
  clearTimeout(flashTimer)
  flashTimer = window.setTimeout(() => { status.value = dirty.value ? '未保存' : '已保存' }, 2400)
}

async function doOpen() {
  try {
    const [p, c] = await Files.Open()
    if (!p) return
    loading = true
    content.value = c
    editorInstance?.action(replaceAll(c))
    path.value = p
    setTimeout(() => { loading = false; dirty.value = false; flash(`已打开 ${p.split('/').pop()}`) }, 300)
  } catch (e) { flash(`打开失败: ${String(e)}`, 'error') }
}

async function doSave() {
  try {
    if (path.value) {
      await Files.Save(path.value, content.value)
      dirty.value = false
      flash(`已保存 ${name.value}`)
    } else {
      const p = await Files.SaveAs(content.value)
      if (!p) return
      path.value = p
      dirty.value = false
      flash(`已保存 ${name.value}`)
    }
  } catch (e) { flash(`保存失败: ${String(e)}`, 'error') }
}

function doNew() {
  if (dirty.value) { confirmState.value = 'new'; return }
  reset()
}

function reset() {
  loading = true
  content.value = ''
  path.value = ''
  editorInstance?.action(replaceAll(''))
  setTimeout(() => { loading = false; dirty.value = false; status.value = '新建文档' }, 300)
}

// 菜单栏事件（Go -> 前端）
function pmKey(key: string, shift = false) {
  const pm = document.querySelector('.live .ProseMirror')
  pm?.dispatchEvent(new KeyboardEvent('keydown', { key, metaKey: true, shiftKey: shift, bubbles: true, cancelable: true }))
}
Events.On('menu:new', () => doNew())
Events.On('menu:open', () => doOpen())
Events.On('menu:save', () => doSave())
Events.On('menu:undo', () => pmKey('z'))
Events.On('menu:redo', () => pmKey('z', true))
Events.On('menu:toggle-mode', () => { mode.value = mode.value === 'edit' ? 'preview' : 'edit' })
Events.On('menu:theme', (e: unknown) => {
  const d = (e as { data?: unknown }).data
  const id = Array.isArray(d) ? d[0] : d
  if (typeof id === 'string') applyTheme(id)
})

// 双击顶栏 = 最大化/还原（非全屏）；全屏走系统绿键或「视图 > 全屏」
function onBarDblClick(e: MouseEvent) {
  if ((e.target as HTMLElement).closest('button, select')) return
  Window.ToggleMaximise().catch(() => {})
}

function onKey(e: KeyboardEvent) {
  if (confirmState.value) {
    if (e.key === 'Escape') confirmState.value = null
    return
  }
  const mod = e.metaKey || e.ctrlKey
  if (!mod) return
  const k = e.key.toLowerCase()
  if (k === 's') { e.preventDefault(); doSave() }
  else if (k === 'o') { e.preventDefault(); doOpen() }
  else if (k === 'n') { e.preventDefault(); doNew() }
  else if (k === '/') { e.preventDefault(); mode.value = mode.value === 'edit' ? 'preview' : 'edit' }
}

onMounted(async () => {
  window.addEventListener('keydown', onKey)
  // 命令行参数打开文件：markpad file.md —— 在编辑器创建前载入，作为初始文档
  try {
    const [p, c] = await Files.StartupFile()
    if (p) {
      content.value = c
      path.value = p
      dirty.value = false
      status.value = `已打开 ${p.split('/').pop()}`
    }
  } catch {
    // shortcut: 浏览器预览下 wails Call 必然失败，静默降级；桌面端读坏文件也保持默认文档
  }
  editorInstance = await Editor.make()
    .config((ctx) => {
      ctx.set(rootCtx, editorEl.value!)
      ctx.set(defaultValueCtx, content.value)
      ctx.get(listenerCtx).markdownUpdated((_ctx, md) => {
        const changed = md !== content.value
        content.value = md
        if (changed) markDirty()
      })
    })
    .use(commonmark)
    .use(gfm)
    .use(history)
    .use(listener)
    .create()
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  editorInstance?.destroy()
})
</script>

<template>
  <div class="app">
    <header class="bar" @dblclick="onBarDblClick">
      <div class="bar-left">
        <span class="file">{{ name }}<i v-if="dirty" class="dot" title="未保存" /></span>
      </div>
      <div class="bar-right">
        <select class="btn theme-select" aria-label="主题" :value="theme" @change="applyTheme(($event.target as HTMLSelectElement).value)">
          <option v-for="t in THEMES" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
        <div class="seg" role="tablist" aria-label="视图模式">
          <button
            class="seg-btn"
            role="tab"
            :aria-selected="mode === 'edit'"
            :class="{ on: mode === 'edit' }"
            @click="mode = 'edit'"
          >编辑</button>
          <button
            class="seg-btn"
            role="tab"
            :aria-selected="mode === 'preview'"
            :class="{ on: mode === 'preview' }"
            @click="mode = 'preview'"
          >预览</button>
        </div>
      </div>
    </header>

    <main class="stage">
      <div v-show="mode === 'edit'" class="live md" ref="editorEl" role="textbox" aria-multiline="true" aria-label="Markdown 文档" />
      <article v-show="mode === 'preview'" class="preview md" v-html="html" />
    </main>

    <footer class="status">
      <span :class="['msg', statusKind]" role="status">{{ status }}</span>
      <span class="stats">{{ stats.words }} 词 · {{ stats.chars }} 字符 · {{ stats.lines }} 行</span>
    </footer>

    <div v-if="confirmState" class="veil" @click.self="confirmState = null" @keydown="modalKey">
      <div class="modal" role="alertdialog" aria-modal="true" aria-labelledby="dp-title" aria-describedby="dp-desc">
        <h2 id="dp-title">文档未保存</h2>
        <p id="dp-desc">{{ confirmState === 'new' ? '新建会放弃当前更改。' : '关闭窗口会丢失未保存的更改。' }}</p>
        <div class="modal-actions">
          <button class="btn" @click="confirmState = null">取消</button>
          <button class="btn" @click="confirmDiscard">{{ confirmState === 'new' ? '放弃并新建' : '放弃并关闭' }}</button>
          <button class="btn primary" @click="confirmSave">{{ confirmState === 'new' ? '保存并新建' : '保存并关闭' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style>
/* ds-allow-hardcode:start: 单文件应用，布局 px 为一次性结构值；颜色与对比度均走 :root token */
:root, [data-theme='warm'] {
  --paper: #faf7f2;
  --surface: #f1ede5;
  --ink: #2b2620;
  --ink-strong: #1d1913;
  --muted: #6e675a;
  --hairline: #e4ded2;
  --accent: #9a5b2d;
  --accent-hover: #84491f;
  --accent-ink: #fffdf9;
  --code-bg: #efe9de;
  --focus-ring: rgba(154, 91, 45, 0.4);
}

[data-theme='pure'] {
  --paper: #ffffff;
  --surface: #f6f5f2;
  --ink: #292521;
  --ink-strong: #1c1915;
  --muted: #6e6a62;
  --hairline: #e7e4de;
  --accent: #94572b;
  --accent-hover: #7d4620;
  --accent-ink: #fffdf9;
  --code-bg: #f1efe9;
  --focus-ring: rgba(148, 87, 43, 0.4);
}

[data-theme='dark'] {
  --paper: #1e1b16;
  --surface: #26221b;
  --ink: #e8e2d6;
  --ink-strong: #f5f0e6;
  --muted: #9a9284;
  --hairline: #3b352c;
  --accent: #a2662f;
  --accent-hover: #b5763a;
  --accent-ink: #fffdf9;
  --code-bg: #2d2820;
  --focus-ring: rgba(197, 138, 88, 0.5);
}

[data-theme='vsc-dark'] {
  --paper: #1e1e1e;
  --surface: #252526;
  --ink: #cccccc;
  --ink-strong: #e7e7e7;
  --muted: #9d9d9d;
  --hairline: #3c3c3c;
  --accent: #0078d4;
  --accent-hover: #026ec1;
  --accent-ink: #ffffff;
  --code-bg: #292929;
  --focus-ring: rgba(55, 148, 255, 0.5);
}

[data-theme='vsc-light'] {
  --paper: #ffffff;
  --surface: #f3f3f3;
  --ink: #333333;
  --ink-strong: #2b2b2b;
  --muted: #616161;
  --hairline: #e7e7e7;
  --accent: #0068b8;
  --accent-hover: #005a9e;
  --accent-ink: #ffffff;
  --code-bg: #f5f5f5;
  --focus-ring: rgba(0, 120, 212, 0.4);
}

[data-theme='green'] {
  --paper: #e9ede2;
  --surface: #dde3d4;
  --ink: #2a2d26;
  --ink-strong: #1d201b;
  --muted: #5e655a;
  --hairline: #ccd4c0;
  --accent: #5a7a4a;
  --accent-hover: #4c693e;
  --accent-ink: #fffdf9;
  --code-bg: #e0e5d7;
  --focus-ring: rgba(90, 122, 74, 0.45);
}

* { box-sizing: border-box; }

html, body, #app { height: 100%; }

body {
  margin: 0;
  background: var(--paper);
  color: var(--ink);
  font: 15px/1.7 -apple-system, 'PingFang SC', 'Helvetica Neue', sans-serif;
  -webkit-font-smoothing: antialiased;
}

.app { display: flex; flex-direction: column; height: 100%; }

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 14px 0 84px;
  height: 48px;
  flex: none;
  background: var(--surface);
  border-bottom: 1px solid var(--hairline);
  -webkit-app-region: drag;
}

.bar-left { display: flex; align-items: center; gap: 10px; min-width: 0; }
.file { font-size: 13px; color: var(--ink-strong); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.dot { display: inline-block; width: 7px; height: 7px; margin-left: 6px; border-radius: 50%; background: var(--accent); }

.bar-right { display: flex; align-items: center; gap: 8px; -webkit-app-region: no-drag; }

.seg {
  display: flex;
  padding: 2px;
  border: 1px solid var(--hairline);
  border-radius: 8px;
  background: var(--paper);
}
.seg-btn {
  padding: 3px 12px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--muted);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}
.seg-btn.on { background: var(--accent); color: var(--accent-ink); }
.seg-btn.on:hover { background: var(--accent-hover); }

.btn {
  padding: 5px 13px;
  border: 1px solid var(--hairline);
  border-radius: 8px;
  background: var(--paper);
  color: var(--ink-strong);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
  transition: background 0.12s ease, border-color 0.12s ease;
}
.btn:hover { background: var(--surface); border-color: var(--muted); }
.btn:active { transform: translateY(0.5px); background: var(--code-bg); }
.btn:disabled { opacity: 0.45; cursor: not-allowed; }
.btn:focus-visible, .seg-btn:focus-visible {
  outline: 2px solid var(--focus-ring);
  outline-offset: 1px;
}
.btn.primary { background: var(--accent); border-color: var(--accent); color: var(--accent-ink); }
.btn.primary:hover { background: var(--accent-hover); }

.stage { flex: 1; min-height: 0; overflow: hidden; }

.preview {
  width: 100%;
  max-width: 46rem;
  height: 100%;
  margin: 0 auto;
  padding: 36px 24px 64px;
  overflow-y: auto;
}

.live {
  width: 100%;
  max-width: 46rem;
  height: 100%;
  margin: 0 auto;
  padding: 36px 24px 64px;
  overflow-y: auto;
}
.live .ProseMirror { outline: none; min-height: 100%; }
.live .ProseMirror > p:first-child:has(> br.ProseMirror-trailingBreak:only-child)::before {
  content: '开始输入 Markdown…';
  color: var(--muted);
}

.md h1, .md h2, .md h3, .md h4 { line-height: 1.35; color: var(--ink-strong); }
.md h1 { font-size: 1.9em; margin: 0.6em 0 0.4em; }
.md h2 { font-size: 1.4em; margin: 1.2em 0 0.4em; }
.md h3 { font-size: 1.15em; margin: 1em 0 0.3em; }
.md p { margin: 0.6em 0; }
.md a { color: var(--accent); }
.md code {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 0.86em;
  background: var(--code-bg);
  padding: 0.15em 0.4em;
  border-radius: 4px;
}
.md pre { background: var(--code-bg); padding: 14px 16px; border-radius: 8px; overflow-x: auto; }
.md pre code { background: none; padding: 0; }
.md blockquote {
  margin: 0.8em 0;
  padding: 0.2em 1em;
  border-left: 3px solid var(--hairline);
  color: var(--muted);
}
.md table { border-collapse: collapse; width: 100%; margin: 0.8em 0; font-size: 0.92em; }
.md th, .md td { border: 1px solid var(--hairline); padding: 6px 12px; text-align: left; }
.md th { background: var(--code-bg); }
.md hr { border: 0; border-top: 1px solid var(--hairline); margin: 1.6em 0; }
.md ul, .md ol { padding-left: 1.6em; }
.md li p { margin: 0; }

.status {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  height: 30px;
  padding: 0 16px;
  flex: none;
  font-size: 12px;
  color: var(--muted);
  border-top: 1px solid var(--hairline);
  background: var(--surface);
}
.msg.error { color: #a03a2a; }
.stats { white-space: nowrap; }

.veil {
  position: fixed;
  inset: 0;
  background: rgba(29, 25, 19, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10;
}
.modal {
  width: min(92vw, 380px);
  background: var(--paper);
  border: 1px solid var(--hairline);
  border-radius: 12px;
  padding: 20px;
}
.modal h2 { margin: 0 0 6px; font-size: 16px; color: var(--ink-strong); }
.modal p { margin: 0 0 16px; font-size: 13px; color: var(--muted); }
.modal-actions { display: flex; gap: 8px; justify-content: flex-end; flex-wrap: wrap; }

.theme-select {
  appearance: none;
  padding-right: 26px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='6'%3E%3Cpath d='M1 1l4 4 4-4' stroke='%236e675a' fill='none' stroke-width='1.5'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 9px center;
}
[data-theme='dark'] .theme-select, [data-theme='vsc-dark'] .theme-select {
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='6'%3E%3Cpath d='M1 1l4 4 4-4' stroke='%23b8b2a4' fill='none' stroke-width='1.5'/%3E%3C/svg%3E");
}

@media (min-width: 720px) {
  .bar { padding-left: 92px; }
  .preview, .live { padding: 48px 32px 80px; }
}
/* ds-allow-hardcode:end */
</style>
