import { knowThread } from '@/__tests__/__fixtures__/workspace/known-threads'
import '@/styles/text/selection.css'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { PaneChannel } from '@/sdk/pane/pane-channel'
import { refuseRemoteLoopback } from '@/lib/workspace/workspace-link'
import { toast } from '@/features/window/stores/notice/toast-store'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { toastManager } from '@/lib/interaction/toast-manager'
import { openPreview } from '@/features/editor/documents/open/open-preview'
import { workspaceRef } from '@/lib/api/document/documents'
import { handleMarkdownAnchorContextMenu } from '@/components/ui/link/link-menu'
import { SETTINGS_FRAME_VERSION } from '@/sdk/sdk-limits'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const shell = vi.hoisted(() => ({ channel: null as PaneChannel | null }))
vi.mock('@/sdk/shell/shell-channel', () => ({ shellChannel: () => shell.channel }))
vi.mock('@/core/stream/stream', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/core/stream/stream')>()),
  startStream: () => () => undefined,
}))
vi.mock('@/lib/events/connect', () => ({ connectDaemonEvents: () => () => undefined }))

const { bootPane } = await import('@/entries/pane/pane-boot')

const CACHE_KEY = 'crowbar.bootstrap.appearance.v2'

const cachedThemeType = () =>
  (JSON.parse(localStorage.getItem(CACHE_KEY) ?? '{}') as { themeType?: string }).themeType

afterEach(() => {
  shell.channel = null
  document.body.innerHTML = ''
  document.documentElement.classList.remove('dark')
  localStorage.clear()
  resetEntities()
})

describe('bootPane', () => {
  it('refuses to run outside the Crowbar shell', () => {
    expect(() => bootPane('chat')).toThrow(/runs inside the Crowbar shell/)
  })

  it.each([
    {
      name: 'shows a toast raised in the pane, even before boot, in the shell toast host',
      pane: 'core.editor',
      before: () =>
        toastManager.add({
          id: 'early',
          type: 'error',
          title: 'Open the pane',
          description: 'gone',
        }),
      after: (post: ReturnType<typeof vi.fn>) => {
        toastManager.add({ id: 'late', type: 'success', title: 'Saved' })
        const toasts = post.mock.calls
          .map(([text]) => JSON.parse(text as string) as { kind: string })
          .filter((frame) => frame.kind === 'shell.toast')
        expect(toasts).toEqual([
          expect.objectContaining({
            key: 'early',
            tone: 'error',
            title: 'Open the pane',
            description: 'gone',
          }),
          expect.objectContaining({ key: 'late', tone: 'success', title: 'Saved', pinned: false }),
        ])
      },
    },
    {
      name: 'asks the shell to open a linked file as the preview tab, not this pane',
      pane: 'core.editor',
      before: () => undefined,
      after: (post: ReturnType<typeof vi.fn>) => {
        void openPreview(workspaceRef('ws1', 'src/pricing.ts'))
        const opens = post.mock.calls
          .map(([text]) => JSON.parse(text as string) as { kind: string })
          .filter((frame) => frame.kind === 'pane.open')
        expect(opens).toEqual([
          expect.objectContaining({
            typeId: 'core.editor',
            file: 'src/pricing.ts',
            mode: 'preview',
          }),
        ])
      },
    },
  ])('$name', ({ pane, before, after }) => {
    const post = vi.fn()
    shell.channel = { post, onmessage: null } as unknown as PaneChannel
    document.body.innerHTML = '<div id="root"></div>'
    before()

    bootPane(pane)

    after(post)
  })

  it('tells the user a localhost link of a remote workspace is not theirs to open', () => {
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    resetHostWorld()
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p-remote', 'h1'))
    knowThread({ projectId: 'p-remote', repoId: 'r', wsId: 'w-remote' })
    shell.channel = { post: () => undefined, onmessage: null }
    document.body.innerHTML = '<div id="root"></div>'
    bootPane('core.chat')

    expect(refuseRemoteLoopback('http://localhost:3000/', 'w-remote')).toBe(true)

    expect(info.mock.calls[0]?.[0]).toContain('Build box')
    info.mockRestore()
    resetHostWorld()
  })

  it.each([
    { shown: 'light', remembered: 'dark' },
    { shown: 'dark', remembered: 'light' },
  ])(
    'stays $shown when the settings follow the theme and the page remembers $remembered',
    async ({ shown, remembered }) => {
      localStorage.setItem(
        CACHE_KEY,
        JSON.stringify({ version: 1, themeId: 'crowbar', themeType: remembered }),
      )
      const channel: PaneChannel = { post: () => undefined, onmessage: null }
      shell.channel = channel
      document.body.innerHTML = '<div id="root"></div>'
      bootPane('core.chat')
      const send = (frame: object) => channel.onmessage?.(JSON.stringify({ sdk: 1, ...frame }))

      send({ kind: 'theme', tokens: { 'theme-type': shown } })
      send({ kind: 'settings', version: SETTINGS_FRAME_VERSION, values: {} })

      const dark = () => document.documentElement.classList.contains('dark')
      expect(dark()).toBe(shown === 'dark')
      await vi.waitFor(() => expect(cachedThemeType()).toBe(shown))
      expect(dark()).toBe(shown === 'dark')
    },
  )
})

describe('the colours the shell sends to a booted pane', () => {
  const sent = {
    'theme-type': 'light',
    primary: '#606c38',
    brand: '#606c38',
    muted: '#6a6a65',
    accent: '#606c38',
    border: '#e4e4e4',
    warning: '#b45309',
    radius: '10px',
  }

  it.each([
    { token: 'primary', shown: '#606c38' },
    { token: 'brand', shown: '#606c38' },
    { token: 'muted', shown: '' },
    { token: 'accent', shown: '' },
    { token: 'border', shown: '' },
    { token: 'warning', shown: '' },
    { token: 'radius', shown: '' },
  ])('sets --$token to "$shown"', ({ token, shown }) => {
    const channel: PaneChannel = { post: () => undefined, onmessage: null }
    shell.channel = channel
    document.body.innerHTML = '<div id="root"></div>'
    bootPane('core.chat')

    channel.onmessage?.(JSON.stringify({ sdk: 1, kind: 'theme', tokens: sent }))

    expect(document.documentElement.style.getPropertyValue(`--${token}`)).toBe(shown)
  })
})

const bootWith = (html: string) => {
  shell.channel = { post: () => undefined, onmessage: null }
  document.body.innerHTML = `<div id="root">${html}</div>`
  bootPane('core.chat')
}
const byId = (id: string) => document.getElementById(id)!

describe('text selection in a booted pane', () => {
  it.each([
    { name: 'chrome', html: '<div id="t">Run</div>', select: 'none' },
    { name: 'a button label', html: '<button><span id="t">Send</span></button>', select: 'none' },
    { name: 'opted-in content', html: '<div id="t" data-selectable>x</div>', select: 'text' },
    {
      name: 'deep inside opted-in content',
      html: '<div data-selectable><p><code id="t">x</code></p></div>',
      select: 'text',
    },
    { name: 'an input', html: '<input id="t" />', select: 'text' },
    { name: 'a textarea', html: '<textarea id="t"></textarea>', select: 'text' },
    { name: 'a rich editor', html: '<div id="t" contenteditable="true">hi</div>', select: 'text' },
    {
      name: 'text inside a rich editor',
      html: '<div contenteditable="true"><p><b id="t">hi</b></p></div>',
      select: 'text',
    },
    {
      name: 'a non-editable island',
      html: '<div id="t" contenteditable="false">locked</div>',
      select: 'none',
    },
  ])('$name is selectable: $select', ({ html, select }) => {
    bootWith(html)

    expect(getComputedStyle(byId('t')).getPropertyValue('user-select')).toBe(select)
  })
})

describe('the stock browser context menu in a booted pane', () => {
  const rightClick = (target: Element) => {
    const event = new MouseEvent('contextmenu', { bubbles: true, cancelable: true })
    target.dispatchEvent(event)
    return event
  }
  const doc = document as { elementFromPoint: Document['elementFromPoint'] | undefined }
  let underPointer: () => Element | null = () => null

  beforeEach(() => {
    underPointer = () => null
    doc.elementFromPoint = () => underPointer()
  })

  afterEach(() => {
    delete doc.elementFromPoint
    window.getSelection()?.removeAllRanges()
    delete (window as unknown as Record<string, unknown>).__CROWBAR__
    vi.restoreAllMocks()
  })

  it.each([
    { name: 'plain chrome', html: '<div><span id="t">Reply</span></div>', stock: false },
    { name: 'an input', html: '<input id="t" />', stock: true },
    { name: 'a textarea', html: '<textarea id="t"></textarea>', stock: true },
    {
      name: 'text inside a rich editor',
      html: '<div contenteditable="true"><p><span id="t">draft</span></p></div>',
      stock: true,
    },
    {
      name: 'a non-editable island',
      html: '<div contenteditable="false"><span id="t">card</span></div>',
      stock: false,
    },
  ])('is shown on $name: $stock', ({ html, stock }) => {
    bootWith(html)

    expect(rightClick(byId('t')).defaultPrevented).toBe(!stock)
  })

  it('keeps Copy and Paste where a surface moved its text field under the pointer', () => {
    bootWith('<div><textarea id="field"></textarea><div id="t">$ ls</div></div>')
    byId('t').addEventListener('contextmenu', () => {
      underPointer = () => byId('field')
    })

    expect(rightClick(byId('t')).defaultPrevented).toBe(false)
  })

  it('stays available for Copy on selected selectable text, and only there', () => {
    bootWith('<p data-selectable><span id="t">picked</span></p><p id="other">elsewhere</p>')
    const range = document.createRange()
    range.selectNodeContents(byId('t'))
    window.getSelection()!.addRange(range)

    expect(rightClick(byId('t')).defaultPrevented).toBe(false)
    expect(rightClick(byId('other')).defaultPrevented).toBe(true)
  })

  it('leaves a surface that shows its own Crowbar menu to that menu', async () => {
    bootWith('<a id="t" href="https://example.com/docs">docs</a>')
    ;(window as unknown as Record<string, unknown>).__CROWBAR__ = {
      api: 'crowbar://local',
      host: 'local',
    }
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(new Response(JSON.stringify({ path: null })))
    const link = byId('t')
    link.addEventListener('contextmenu', (e) =>
      handleMarkdownAnchorContextMenu(e, link.getAttribute('href'), null),
    )

    expect(rightClick(link).defaultPrevented).toBe(true)
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
  })
})
