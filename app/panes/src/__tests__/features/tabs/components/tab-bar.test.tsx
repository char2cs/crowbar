import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createElement } from 'react'
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/constants/pane'
import type { PaneGroup } from '@/features/panes/types/pane'
import type { EditorContent } from '@/features/panes/types/editor-content'
import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { useSettingsStore } from '@/features/settings/store'

const sidebar = vi.hoisted(() => ({ open: true }))
vi.mock('@/components/ui/sidebar', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/components/ui/sidebar')>()
  return {
    ...actual,
    useSidebar: () => ({ open: sidebar.open, toggleSidebar: () => {} }),
  }
})

const iconRenderCounts = new Map<string, number>()
vi.mock('@/features/file-explorer/components/file-explorer-icon', () => ({
  FileExplorerIcon: ({ fileName }: { fileName: string }) => {
    iconRenderCounts.set(fileName, (iconRenderCounts.get(fileName) ?? 0) + 1)
    return createElement('span', { 'data-testid': 'file-icon' })
  },
}))

vi.mock('@/features/tabs/components/tab-context-menu', async () => ({
  default: (await import('@/__tests__/__fixtures__/tab-context-menu-probe')).TabContextMenuProbe,
}))

import TabBar from '@/features/tabs/components/tab-bar'
import {
  activeTab,
  chooseFromMenu,
  createProfiledTabBar,
  dragFirstTab,
  expectSoleTabSurvived,
  makeEditorBuffer,
  mountBar,
  mountFiveTabs,
  patchEditor,
  previewState,
  remainingIds,
  setupMultiPaneStore,
  setupSoleTabStore,
  setupStore,
  setupTwoPaneStore,
} from '@/__tests__/__fixtures__/tab-bar-world'
import { menuProbe } from '@/__tests__/__fixtures__/tab-context-menu-probe'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'

beforeEach(resetChatStore)
afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})
import * as fileTreeHandlers from '@/features/files/lib/file-tree-handlers'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'

function makeChat(overrides: Partial<AgentChat> = {}): AgentChat {
  return {
    id: 'chat-1',
    workspaceId: 'w1',
    title: 'My Chat',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: '',
    createdAt: new Date().toISOString(),
    parentId: '',
    ...overrides,
  } as AgentChat
}

function seededPane(
  pane: PaneGroup,
  buffers: EditorContent[],
  activeEditorTabId: string | null,
): PaneGroup {
  return { ...pane, editorTabIds: buffers.map((b) => b.id), activeEditorTabId }
}

function appendBuffer(index: number): void {
  windowPaneStore.setState((s) => {
    s.buffers.push(makeEditorBuffer(index))
    s.panes[ROOT_PANE_ID].editorTabIds.push(`buf-${index}`)
    return s
  })
}

function setupPaneStore({
  buffers = [],
  chatId = null,
  activeEditorTabId = buffers[0]?.id ?? null,
}: {
  buffers?: EditorContent[]
  chatId?: string | null
  activeEditorTabId?: string | null
}) {
  const store = createWorkspaceStore('w1')
  if (chatId) writeChat({ repoId: 'repo-1', ...makeChat({ id: chatId }) })
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((s) => {
    s.buffers = buffers
    s.panes[ROOT_PANE_ID] = seededPane(s.panes[ROOT_PANE_ID], buffers, activeEditorTabId)
    return s
  })
  if (chatId) windowPaneStore.getState().paneActions.openChat(chatId)
  return store
}

function renderTabBar(
  store: ReturnType<typeof createWorkspaceStore>,
  props: Partial<React.ComponentProps<typeof TabBar>> = {},
) {
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(TabBar, { paneId: ROOT_PANE_ID, ...props }),
    ),
  )
}

describe('TabBar "+" placement', () => {
  it('renders the + as the last child INSIDE the scrolling tab container, not as a sibling after it', () => {
    const buffers = [makeEditorBuffer(0), makeEditorBuffer(1), makeEditorBuffer(2)]
    const store = setupPaneStore({ buffers })

    renderTabBar(store)

    const addButton = screen.getByRole('button', { name: 'New tab' })
    const scrollContainer = screen.getByTestId('editor-tab-scroller')
    expect(scrollContainer).not.toBeNull()

    expect(addButton.parentElement).toBe(scrollContainer)
    expect(scrollContainer.lastElementChild).toBe(addButton)

    const tabs = screen.getAllByRole('tab')
    expect(tabs).toHaveLength(3)
    for (const tab of tabs) {
      expect(scrollContainer.contains(tab)).toBe(true)
    }
  })

  it('flows to stay the last child as tabs are added', () => {
    const buffers = [makeEditorBuffer(0)]
    const store = setupPaneStore({ buffers })

    renderTabBar(store)

    act(() => appendBuffer(1))

    const addButton = screen.getByRole('button', { name: 'New tab' })
    const scrollContainer = screen.getByTestId('editor-tab-scroller')
    expect(scrollContainer.lastElementChild).toBe(addButton)
  })
})

describe('TabBar "+" click behaviour', () => {
  beforeEach(() => {
    setActiveWorkspaceId('w-in-view')
  })
  afterEach(() => setActiveWorkspaceId(null))

  it('focuses this pane and opens a New Tab page in it, with no menu', async () => {
    const user = userEvent.setup()
    const buffers = [makeEditorBuffer(0)]
    const store = setupPaneStore({ buffers, chatId: 'chat-1' })
    renderTabBar(store, { wsId: 'w-pane' })
    act(() => {
      windowPaneStore.getState().paneActions.setActivePane('some-other-pane-first')
    })

    await user.click(screen.getByRole('button', { name: 'New tab' }))

    expect(screen.queryByRole('menuitem')).toBeNull()
    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
    const pane = windowPaneStore.getState().panes[ROOT_PANE_ID]
    expect(pane?.editorTabIds).toHaveLength(2)
    const page = windowPaneStore.getState().buffers.find((b) => b.id === pane?.editorTabIds[1])
    expect(page).toMatchObject({ type: 'newTabPage', name: 'New Tab', workspaceId: 'w-pane' })
    expect(pane?.activeEditorTabId).toBe(page?.id)
    expect(screen.getByRole('tab', { name: 'New Tab' })).toHaveAttribute('aria-selected', 'true')
  })

  it('a second + focuses the open New Tab instead of stacking another', async () => {
    const user = userEvent.setup()
    const store = setupPaneStore({ buffers: [makeEditorBuffer(0)], chatId: 'chat-1' })
    renderTabBar(store, { wsId: 'w-pane' })

    await user.click(screen.getByRole('button', { name: 'New tab' }))
    await user.click(screen.getByRole('tab', { name: 'file-0.ts' }))
    await user.click(screen.getByRole('button', { name: 'New tab' }))

    expect(screen.getAllByRole('tab', { name: 'New Tab' })).toHaveLength(1)
    const pane = windowPaneStore.getState().panes[ROOT_PANE_ID]
    expect(pane?.editorTabIds).toHaveLength(2)
    expect(pane?.activeEditorTabId).toBe(pane?.editorTabIds[1])
  })
})

describe('TabBar pane-top-row anatomy', () => {
  it('the split toggle leads the row, outside the tab scroller', () => {
    const store = setupPaneStore({
      chatId: 'chat-1',
      buffers: [makeEditorBuffer(0)],
    })
    renderTabBar(store)

    const row = screen.getByTestId('pane-top-row')
    const children = Array.from(row.children).map((c) => c.getAttribute('data-role'))
    expect(children[0]).toBe('split-toggle')
  })

  it('draws no chat head of its own for a pane with only its chat', () => {
    const store = setupPaneStore({ chatId: 'chat-1', buffers: [] })
    renderTabBar(store)
    expect(screen.queryByTestId('editor-tab-scroller')).not.toBeInTheDocument()
    expect(screen.queryByTestId('chat-head')).not.toBeInTheDocument()
    expect(screen.getByTestId('pane-top-row')).toBeInTheDocument()
    expect(screen.getByTestId('split-toggle')).toBeInTheDocument()
  })

  it('the split toggle flips PaneGroup.editorOpen', () => {
    const store = setupPaneStore({ chatId: 'chat-1', buffers: [] })
    renderTabBar(store)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorOpen).toBe(false)
    fireEvent.click(screen.getByTestId('split-toggle'))
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorOpen).toBe(true)
  })
})

describe('TabBar — a pane holding nothing draws no chrome for it', () => {
  it('draws no split toggle and no tab strip', () => {
    const store = setupPaneStore({ chatId: null, buffers: [] })
    renderTabBar(store)

    expect(screen.queryByTestId('split-toggle')).not.toBeInTheDocument()
    expect(screen.queryByTestId('editor-tab-scroller')).not.toBeInTheDocument()
  })

  it('keeps the row itself — it carries the window drag region and the traffic-light inset', () => {
    const store = setupPaneStore({ chatId: null, buffers: [] })
    renderTabBar(store)

    const row = screen.getByTestId('pane-top-row')
    expect(row).toBeInTheDocument()
    expect(row).toHaveAttribute('data-tauri-drag-region')
    expect(row.children).toHaveLength(0)
  })

  it('the same pane with a chat in it draws the full row again', () => {
    const store = setupPaneStore({ chatId: 'chat-1', buffers: [] })
    renderTabBar(store)

    expect(screen.getByTestId('split-toggle')).toBeInTheDocument()
  })
})

describe('TabBar — chat as a tab (showChatTab)', () => {
  it('renders the chat as the FIRST entry in the scroller, before real tabs, when showChatTab is set', () => {
    const store = setupPaneStore({
      chatId: 'chat-1',
      buffers: [makeEditorBuffer(0)],
      activeEditorTabId: null,
    })
    renderTabBar(store, { showChatTab: true })

    const scroller = screen.getByTestId('editor-tab-scroller')
    const chatTab = screen.getByTestId('chat-tab-item')
    expect(scroller.contains(chatTab)).toBe(true)
    expect(scroller.firstElementChild).toBe(chatTab)
  })

  it('never renders the chat tab when showChatTab is not set (default)', () => {
    const store = setupPaneStore({ chatId: 'chat-1', buffers: [makeEditorBuffer(0)] })
    renderTabBar(store)

    expect(screen.queryByTestId('chat-tab-item')).not.toBeInTheDocument()
  })

  it('is active exactly when the pane has chatSelected (defaults true — unset reads as selected)', () => {
    const store = setupPaneStore({
      chatId: 'chat-1',
      buffers: [makeEditorBuffer(0)],
    })
    renderTabBar(store, { showChatTab: true })

    expect(screen.getByTestId('chat-tab-item')).toHaveAttribute('aria-selected', 'true')
    const fileTab = screen.getByRole('tab', { name: /file-0\.ts/ })
    expect(fileTab).toHaveAttribute('aria-selected', 'false')
  })

  it('clicking it selects the chat and activates this pane', () => {
    const store = setupPaneStore({
      chatId: 'chat-1',
      buffers: [makeEditorBuffer(0)],
      activeEditorTabId: 'buf-0',
    })
    renderTabBar(store, { showChatTab: true })

    act(() => {
      windowPaneStore.getState().paneActions.setActivePane('some-other-pane-first')
    })

    fireEvent.click(screen.getByTestId('chat-tab-item'))

    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatSelected).toBe(true)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.activeEditorTabId).toBe('buf-0')
    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('clicking a real tab while the chat is selected switches away from the chat', () => {
    const store = setupPaneStore({
      chatId: 'chat-1',
      buffers: [makeEditorBuffer(0)],
      activeEditorTabId: null,
    })
    renderTabBar(store, { showChatTab: true })

    fireEvent.click(screen.getByRole('tab', { name: /file-0\.ts/ }))

    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.activeEditorTabId).toBe('buf-0')
  })
})

describe('TabBar context menu', () => {
  beforeEach(() => {
    menuProbe.onRevealInFinder = undefined
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('reveals a tab’s file in the workspace the tab belongs to, not the pane’s', () => {
    const reveal = vi.spyOn(fileTreeHandlers, 'revealInFolder').mockImplementation(() => {})
    const store = setupPaneStore({ buffers: [{ ...makeEditorBuffer(0), workspaceId: 'w-tab' }] })
    renderTabBar(store, { wsId: 'w-pane' })

    fireEvent.contextMenu(screen.getByRole('tab', { name: /file-0\.ts/ }))
    menuProbe.onRevealInFinder?.('src/a.ts')

    expect(reveal).toHaveBeenCalledExactlyOnceWith('w-tab', 'src/a.ts')
  })

  it('offers no Reveal while no tab’s menu is open, rather than guessing a workspace', () => {
    const store = setupPaneStore({ buffers: [makeEditorBuffer(0)] })
    renderTabBar(store, { wsId: 'w-pane' })

    expect(menuProbe.onRevealInFinder).toBeUndefined()
  })

  it('offers no Reveal for a tab whose workspace lives on a remote host', () => {
    resetHostWorld()
    pairRemoteHost('host-1')
    loadProjects(projectOn('p-remote', 'host-1'))
    recordWorkspaceScope({ projectId: 'p-remote', repoId: 'r1', wsId: 'w-remote' })
    const store = setupPaneStore({ buffers: [{ ...makeEditorBuffer(0), workspaceId: 'w-remote' }] })
    renderTabBar(store, { wsId: 'w-remote' })

    fireEvent.contextMenu(screen.getByRole('tab', { name: /file-0\.ts/ }))

    expect(menuProbe.onRevealInFinder).toBeUndefined()
    resetHostWorld()
  })
})

describe('TabBar — build readout beside the reopen toggle', () => {
  afterEach(() => {
    sidebar.open = true
    vi.restoreAllMocks()
  })

  function renderHiddenAtEdge(side: 'left' | 'right') {
    sidebar.open = false
    useSettingsStore.setState((state) => {
      state.settings.buildBadgeOverride = 'beta'
      state.settings.sidebarPosition = side
    })
    const rect = { left: 0, top: 0, width: window.innerWidth, height: 32, right: window.innerWidth }
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(rect as DOMRect)
    const store = setupPaneStore({ buffers: [makeEditorBuffer(0)] })
    renderTabBar(store)
  }

  it.each(['left', 'right'] as const)(
    'shows the readout with the toggle when no view strip exists (sidebar %s)',
    (side) => {
      resetWindowPaneStoreForTests()
      renderHiddenAtEdge(side)
      expect(screen.getByRole('button', { name: 'Show sidebar' })).toBeInTheDocument()
      expect(screen.getAllByText(/beta 0\.0\.0-beta\.1/)).toHaveLength(1)
    },
  )

  it('leaves the readout to the view strip once a view exists', () => {
    renderHiddenAtEdge('left')
    expect(screen.getAllByText(/beta 0\.0\.0-beta\.1/)).toHaveLength(1)
    act(() => {
      const { paneActions } = windowPaneStore.getState()
      paneActions.setActiveProject('p1')
      paneActions.openChat('chat-1', { workspaceId: 'w1' })
    })
    expect(screen.queryByText(/beta 0\.0\.0-beta\.1/)).toBeNull()
  })
})

describe('TabBar render isolation', () => {
  beforeEach(() => {
    iconRenderCounts.clear()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('re-renders only the changed tab when one buffer toggles dirty', () => {
    mountFiveTabs()

    const before = new Map(iconRenderCounts)
    expect(before.get('file-2.ts')).toBeGreaterThan(0)

    act(() => patchEditor('buf-2', { isDirty: true }))

    expect(iconRenderCounts.get('file-2.ts')).toBe((before.get('file-2.ts') ?? 0) + 1)
    for (const i of [0, 1, 3, 4]) {
      expect(iconRenderCounts.get(`file-${i}.ts`)).toBe(before.get(`file-${i}.ts`))
    }
  })
})

describe('TabBar handler delegation', () => {
  beforeEach(() => {
    iconRenderCounts.clear()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it.each([
    ['a click', 3, (tab: HTMLElement) => fireEvent.click(tab), activeTab, 'buf-3'],
    [
      'keyboard ArrowRight (activates the next tab)',
      0,
      (tab: HTMLElement) => fireEvent.keyDown(tab, { key: 'ArrowRight' }),
      activeTab,
      'buf-1',
    ],
    [
      'a context-menu',
      2,
      (tab: HTMLElement) => fireEvent.contextMenu(tab),
      () => screen.getByTestId('ctx-menu').getAttribute('data-buffer-id'),
      'buf-2',
    ],
  ])('routes %s to the correct buffer', (_name, index, fire, observe, expected) => {
    mountFiveTabs()

    act(() => void fire(screen.getAllByRole('tab')[index]))

    expect(observe()).toBe(expected)
  })

  it('routes a double-click to the correct buffer (promotes that preview tab)', () => {
    mountFiveTabs({ 1: { isPreview: true } })
    expect(previewState('buf-1')).toBe(true)

    act(() => void fireEvent.doubleClick(screen.getAllByRole('tab')[1]))

    expect(previewState('buf-1')).toBe(false)
  })

  it('routes the close affordance to the correct buffer', () => {
    mountFiveTabs()

    const tab2 = screen.getByRole('tab', { name: /file-2\.ts/ }).closest('.group\\/tab')
    act(() => void fireEvent.click(tab2?.querySelectorAll('button')[1] as HTMLElement))

    expect(windowPaneStore.getState().buffers.some((b) => b.id === 'buf-2')).toBe(false)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).not.toContain('buf-2')
  })
})

describe('TabBar strip-level render isolation', () => {
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('does not re-render the strip when a buffer write leaves rendered fields unchanged', () => {
    const buffers = Array.from({ length: 5 }, (_, i) => makeEditorBuffer(i))
    const store = setupStore(buffers)

    const profiled = createProfiledTabBar(store)
    act(() => void render(profiled.element))

    const baseline = profiled.commits()
    expect(baseline).toBeGreaterThan(0)

    act(() => patchEditor('buf-2', { languageOverride: 'plaintext' }))

    expect(profiled.commits()).toBe(baseline)
  })
})

describe('TabBar Close Others/All/to Right stay scoped to their own pane', () => {
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('"Close All" in one pane never touches a closeable tab belonging to a DIFFERENT pane', () => {
    const { store, rootBufs, bottomBufs } = setupTwoPaneStore()

    chooseFromMenu(store, BOTTOM_PANE_ID, 'close-all')

    for (const b of rootBufs) expect(remainingIds()).toContain(b.id)
    for (const b of bottomBufs) expect(remainingIds()).not.toContain(b.id)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).toEqual(
      rootBufs.map((b) => b.id),
    )
  })

  it.each([
    [
      '"Close Others" in one pane keeps every tab in a DIFFERENT pane',
      'close-others',
      'root-first',
    ],
    [
      '"Close to Right" orders by THIS PANE\'s own tabs, not the flat window-wide buffer array',
      'close-to-right',
      'bottom-first',
    ],
  ] as const)('%s', (_name, action, order) => {
    const { store, rootBufs, bottomBufs } = setupTwoPaneStore(order)

    chooseFromMenu(store, BOTTOM_PANE_ID, action)

    for (const b of rootBufs) expect(remainingIds()).toContain(b.id)
    expect(remainingIds()).toContain(bottomBufs[0].id)
    expect(remainingIds()).not.toContain(bottomBufs[1].id)
  })
})

describe('TabBar honours isUncloseable', () => {
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('middle-click (auxclick) on the sole editor tab does not close it', () => {
    const store = setupSoleTabStore()
    act(() => {
      mountBar(store, ROOT_PANE_ID)
    })

    const tab = screen.getByRole('tab')
    act(() => {
      fireEvent(tab, new MouseEvent('auxclick', { bubbles: true, cancelable: true, button: 1 }))
    })

    expectSoleTabSurvived()
  })

  it('the context menu\'s "Close" on the sole editor tab does not close it', () => {
    chooseFromMenu(setupSoleTabStore(), ROOT_PANE_ID, 'close')

    expectSoleTabSurvived()
  })

  it.each(['close-others', 'close-all', 'close-to-right'])(
    '"%s" does not sweep up an uncloseable editor tab elsewhere in the workspace',
    (action) => {
      chooseFromMenu(setupMultiPaneStore(), BOTTOM_PANE_ID, action)

      expectSoleTabSurvived()
    },
  )
})

it('lifts the dragged tab onto the control surface, whatever the pane behind it is', () => {
  mountFiveTabs()
  const stopDragging = dragFirstTab()
  const preview = document.querySelector('.tab-drag-preview')!
  expect(preview.textContent).toContain('file-0.ts')
  expect(preview.classList.contains('control-surface')).toBe(true)
  expect(preview.closest('[data-drag-overlay]')).not.toBeNull()
  stopDragging()
})
