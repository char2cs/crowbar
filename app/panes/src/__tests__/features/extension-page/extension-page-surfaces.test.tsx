import { act, render, waitFor } from '@testing-library/react'
import { useStore } from 'zustand'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as homeActions from '@/components/layout/action/home-actions'
import * as openActions from '@/components/layout/action/open-actions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { ExtensionPageSurfaces } from '@/features/extension-page/extension-page-surfaces'
import type { ExtensionPageContent } from '@/features/extension-page/extension-page-content'
import { pageSpec } from '@/features/extension-page/offered-tabs'
import { validateLoadedBuffers } from '@/features/panes/lib/layout/persisted-layout'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const router = vi.hoisted(() => ({ navigate: vi.fn() }))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => router.navigate,
}))
vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const openThread = vi.spyOn(openActions, 'openHomeChat').mockResolvedValue()
const newThread = vi.spyOn(homeActions, 'handleCreateHomeThread').mockResolvedValue()

const review = {
  id: 'review',
  title: 'Branch review',
  icon: 'git-pull-request',
  entry: 'ui/index.html#review',
  when: 'thread',
}
const command = (id: string, opens?: { ideTab: string; sidebar: string }) => ({
  id,
  title: id,
  when: '',
  keybinding: '',
  opens: opens && { modal: '', onClose: '', when: '', ...opens },
})
const git = {
  id: 'git',
  name: 'Git',
  uiDigest: '',
  ideTabs: [review, { ...review, id: 'log', title: 'Log', entry: 'ui/log.html' }],
  views: [],
  modals: [],
  commands: [
    command('git.openLog', { ideTab: 'log', sidebar: '' }),
    command('git.showChanges', { ideTab: '', sidebar: 'changes' }),
    command('git.fetch'),
  ],
  actions: [],
  slots: [],
  folders: { owner: false, rename: '', icon: '', iconSources: [], remove: '' },
  settings: [],
  settingsPage: '',
}

const PANE = () => windowPaneStore.getState().activePaneId
const pages = () =>
  windowPaneStore
    .getState()
    .buffers.filter((b): b is ExtensionPageContent => b.type === 'extensionPage')

function Surfaces({ showing }: { showing: boolean }) {
  const buffers = useStore(windowPaneStore, (s) => s.buffers)
  const activeId = useStore(windowPaneStore, (s) => s.panes[PANE()]?.activeEditorTabId ?? null)
  const held = buffers.filter((b): b is ExtensionPageContent => b.type === 'extensionPage')
  return (
    <ExtensionPageSurfaces pages={held} paneId={PANE()} activeId={activeId} showing={showing} />
  )
}

const open = (threadId = 't1', tabId = 'review') => {
  const tab = git.ideTabs.find((t) => t.id === tabId)!
  const spec = pageSpec({ extension: git, tab }, { threadId, workspaceId: 'ws-1' })
  let id = ''
  act(() => {
    id = windowPaneStore.getState().bufferActions.openContent(spec, { paneId: PANE() })
  })
  return id
}

function mount() {
  const view = render(<Surfaces showing />)
  const frames = () => [...view.container.querySelectorAll('iframe')]
  const speak = (frame: HTMLIFrameElement) => {
    const page = frame.contentWindow!
    const posted = vi.spyOn(page, 'postMessage').mockImplementation(() => {})
    const say = (body: object) =>
      act(() => {
        const data = JSON.stringify({ sdk: 1, ...body })
        window.dispatchEvent(new MessageEvent('message', { data, source: page }))
      })
    const sent = () =>
      posted.mock.calls.map(([text]) => JSON.parse(text as string) as Record<string, unknown>)
    const register = () => say({ kind: 'pane.register', typeId: 'ext.git.review' })
    return { say, sent, register }
  }
  return { ...view, frames, speak }
}

const fetched = vi.fn<typeof fetch>()
const answered = (then?: unknown) => () =>
  Promise.resolve(
    new Response(JSON.stringify({ success: true, data: { value: '', then } }), {
      headers: { 'Content-Type': 'application/json' },
    }),
  )

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  extensionStore.setState(extensionStore.getInitialState(), true)
  seedHomeTree('p1', {
    chats: ['t1', 't2', 't3', 't4'].map((id, order) => ({ id, repoId: '', title: id, order })),
  })
  extensionStore.getState().keepContributions('local', [git])
  useMobileScreenStore.setState({ screen: 'ide', filesOpen: false })
  useUIState.setState({ isSettingsOpen: false })
  fetched.mockReset()
  fetched.mockImplementation(answered())
  vi.stubGlobal('fetch', fetched)
  openThread.mockClear()
  newThread.mockClear()
})
afterEach(() => vi.unstubAllGlobals())

describe('ExtensionPageSurfaces', () => {
  it('mounts the picked page with its thread and brings its saved state back', () => {
    open()
    const first = mount()
    const page = first.speak(first.frames()[0])
    page.register()
    expect(page.sent()[0]).toMatchObject({ event: 'mount', params: { threadId: 't1' } })
    page.say({ kind: 'pane.setState', state: { view: 'files' } })
    page.say({ kind: 'pane.setTitle', title: 'Review of t1' })
    const [held] = pages()
    expect(held).toMatchObject({ name: 'Review of t1', state: { view: 'files' } })
    first.unmount()

    const restored = validateLoadedBuffers(
      { panes: windowPaneStore.getState().panes, buffers: pages() },
      { adoptInto: PANE() },
    )
    expect(restored.buffers).toEqual([held])

    const again = mount()
    const reloaded = again.speak(again.frames()[0])
    reloaded.register()
    expect(reloaded.sent()[0]).toMatchObject({ event: 'mount', state: { view: 'files' } })
  })

  it('keeps one page per thread and tab', () => {
    const first = open('t1')
    expect(open('t1')).toBe(first)
    expect(open('t2')).not.toBe(first)
    expect(open('t1', 'log')).not.toBe(first)
  })

  it('keeps two hidden pages warm and drops the one shown longest ago', () => {
    open('t1')
    const view = mount()
    const [oldest] = view.frames()
    open('t2')
    open('t3')
    expect(view.frames()).toHaveLength(3)
    expect(oldest).toBeInTheDocument()
    open('t4')
    expect(view.frames()).toHaveLength(3)
    expect(oldest).not.toBeInTheDocument()
  })

  it('loads nothing while the IDE screen is away, and deactivates instead of dropping', () => {
    open()
    const view = render(<Surfaces showing={false} />)
    expect(view.container.querySelector('iframe')).toBeNull()
    view.rerender(<Surfaces showing />)
    const frame = view.container.querySelector('iframe')!
    view.rerender(<Surfaces showing={false} />)
    expect(view.container.querySelector('iframe')).toBe(frame)
  })

  it('says a switched-off extension is off and opens Settings', () => {
    open()
    extensionStore.getState().keepContributions('local', [])
    const view = mount()
    expect(view.frames()).toEqual([])
    expect(view.getByText('Git is off')).toBeInTheDocument()
    act(() => view.getByRole('button', { name: 'Open Settings' }).click())
    expect(useUIState.getState()).toMatchObject({
      isSettingsOpen: true,
      settingsInitialTab: 'extensions',
    })
  })

  it('draws nothing until the host has said what it has', () => {
    extensionStore.setState(extensionStore.getInitialState(), true)
    open()
    const view = mount()
    expect(view.container.textContent).toBe('')
    expect(view.frames()).toEqual([])
  })

  it.each([
    [{ kind: 'open-thread', thread: 't2' }, openThread, ['p1', 'p1', 't2']],
    [{ kind: 'open-new-thread', parent: '', mode: 'new' }, newThread, ['p1', 'p1']],
  ])('follows %o to the chat screen', async (then, followed, args) => {
    fetched.mockImplementation(answered(then))
    open()
    const view = mount()
    view.speak(view.frames()[0]).say({ kind: 'request', id: 1, method: 'git.diff' })
    await waitFor(() => expect(followed).toHaveBeenCalledWith(...args, router.navigate))
    expect(followed).toHaveBeenCalledTimes(1)
    expect(useMobileScreenStore.getState().screen).toBe('chat')
  })

  it('follows an IDE tab with its params, keeping the thread its own', async () => {
    const params = [
      { id: 'path', value: 'a.rs' },
      { id: 'threadId', value: 'other' },
    ]
    fetched.mockImplementation(answered({ kind: 'open-ide-tab', tab: 'log', params }))
    open()
    const view = mount()
    view.speak(view.frames()[0]).say({ kind: 'request', id: 1, method: 'git.diff' })
    await waitFor(() => expect(pages()).toHaveLength(2))
    expect(pages()[1]).toMatchObject({ tabId: 'log', params: { threadId: 't1', path: 'a.rs' } })
  })

  it('ignores follow-ups the phone has no screen for', async () => {
    fetched.mockImplementation(answered({ kind: 'show-panel', panel: 'changes' }))
    open()
    const view = mount()
    const page = view.speak(view.frames()[0])
    page.say({ kind: 'request', id: 1, method: 'git.diff' })
    page.say({ kind: 'command.run', command: 'git.showChanges' })
    page.say({ kind: 'command.run', command: 'other.openLog' })
    await waitFor(() => expect(page.sent()).toHaveLength(1))
    expect(pages()).toHaveLength(1)
    expect(fetched).toHaveBeenCalledTimes(1)
    expect(useMobileScreenStore.getState().screen).toBe('ide')
  })

  it('runs a page’s command: its own tab, its settings, or its action', async () => {
    open()
    const view = mount()
    const page = view.speak(view.frames()[0])
    page.say({ kind: 'command.run', command: 'git.fetch' })
    await waitFor(() => expect(fetched).toHaveBeenCalledTimes(1))
    expect(JSON.parse(fetched.mock.calls[0][1]!.body as string)).toMatchObject({ id: 'git.fetch' })
    page.say({ kind: 'command.run', command: 'settings.extensions.git' })
    expect(useUIState.getState().isSettingsOpen).toBe(true)
    page.say({ kind: 'command.run', command: 'git.openLog' })
    expect(pages().map((p) => p.tabId)).toEqual(['review', 'log'])
  })
})
