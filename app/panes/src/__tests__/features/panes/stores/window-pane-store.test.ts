import { describe, it, expect, beforeEach, afterEach, onTestFinished, vi } from 'vitest'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { saveWorkspaceLayout } from '@/lib/persistence/layout/workspace-layout'
import { windowPaneStore, type WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import {
  freshWindowPaneStore,
  resetWindowPaneStoreForTests,
} from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  setActiveWorkspaceId,
  getOrCreateWorkspaceStore,
  destroyWorkspaceStore,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { workspaceRef } from '@/lib/api/document/documents'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'

function lastSavedLayout(): WorkspaceLayout {
  return mockSave.mock.calls.at(-1)![0] as WorkspaceLayout
}

async function flushMicrotasks(): Promise<void> {
  for (let i = 0; i < 5; i++) await Promise.resolve()
}

const mockSave = saveWorkspaceLayout as ReturnType<typeof vi.fn>

beforeEach(() => {
  vi.useFakeTimers()
  mockSave.mockClear()
})

afterEach(() => {
  vi.runOnlyPendingTimers()
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('createWindowPaneStore', () => {
  it('pane layout survives switching the active workspace pointer', () => {
    const store = freshWindowPaneStore()
    store.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    setActiveWorkspaceId('ws-2')

    expect(store.getState().paneActions.getPaneById(ROOT_PANE_ID)?.chatId).toBe('chat-1')
  })

  it('initialises with the stage and bottom leaves and an empty band', () => {
    const store = freshWindowPaneStore()
    const state = store.getState()
    expect(Object.keys(state.panes).sort()).toEqual(['bottom-pane', 'root-pane'])
    expect(state.activePaneId).toBe(ROOT_PANE_ID)
    expect(state.buffers).toEqual([])
    expect(state.viewOrder).toEqual([])
    expect(state.activeViewId).toBeNull()
  })
})

describe('windowPaneStore — never destroyed, created once for the window', () => {
  it('the exported singleton is the same object across every import', async () => {
    const a = await import('@/features/panes/stores/window-pane-store')
    const b = await import('@/features/panes/stores/window-pane-store')
    expect(a.windowPaneStore).toBe(b.windowPaneStore)
    expect(a.windowPaneStore).toBe(windowPaneStore)
  })

  it("pane layout survives destroyWorkspaceStore for the chat's own (evicted) workspace", async () => {
    resetWindowPaneStoreForTests()
    getOrCreateWorkspaceStore('ws-evicted')

    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    destroyWorkspaceStore('ws-evicted')
    await flushMicrotasks()

    expect(windowPaneStore.getState().paneActions.getPaneById(ROOT_PANE_ID)?.chatId).toBe('chat-1')
  })

  it('an open editor buffer survives destroyWorkspaceStore for its own (evicted) workspace', async () => {
    resetWindowPaneStoreForTests()
    getOrCreateWorkspaceStore('ws-evicted-2')

    const bufferId = windowPaneStore.getState().bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('ws-evicted-2', '/src/a.ts'),
      name: 'a.ts',
    })

    destroyWorkspaceStore('ws-evicted-2')
    await flushMicrotasks()

    const state = windowPaneStore.getState()
    expect(state.buffers.some((b) => b.id === bufferId)).toBe(true)
    expect(state.panes[ROOT_PANE_ID]?.editorTabIds).toContain(bufferId)
  })
})

describe('windowPaneStore — persistence subscription', () => {
  beforeEach(() => {
    resetWindowPaneStoreForTests()
    vi.runOnlyPendingTimers()
    mockSave.mockClear()
  })

  it('debounces a persisted-field mutation and saves once after 300ms', () => {
    windowPaneStore.getState().paneActions.openChat('chat-1')

    expect(mockSave).not.toHaveBeenCalled()

    vi.advanceTimersByTime(400)

    expect(mockSave).toHaveBeenCalledTimes(1)
  })

  it('a rapid second mutation re-arms the debounce instead of double-saving', () => {
    windowPaneStore.getState().paneActions.openChat('chat-a')
    vi.advanceTimersByTime(100)
    windowPaneStore.getState().paneActions.openChat('chat-b')
    vi.advanceTimersByTime(100)
    expect(mockSave).not.toHaveBeenCalled()

    vi.advanceTimersByTime(300)

    expect(mockSave).toHaveBeenCalledTimes(1)
  })

  it('saves a tab without the reason its document failed to load: the boot reads it again', () => {
    const { bufferActions } = windowPaneStore.getState()
    const id = bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('ws-1', 'a.ts'),
      name: 'a.ts',
    })
    const unavailable = { title: 'Failed to open file', message: 'a.ts' }
    windowPaneStore.setState((s) => ({
      buffers: s.buffers.map((b) => (b.id === id ? { ...b, unavailable } : b)),
    }))
    vi.advanceTimersByTime(300)

    const saved = mockSave.mock.lastCall![0] as { buffers: { id: string }[] }
    expect(saved.buffers.find((b) => b.id === id)).not.toHaveProperty('unavailable')
    expect(windowPaneStore.getState().buffers[0]).toMatchObject({ unavailable })
  })

  it('reports a layout save that fails instead of leaving it unhandled', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => error.mockRestore())
    mockSave.mockRejectedValueOnce(new Error('IndexedDB is unavailable'))

    windowPaneStore.getState().paneActions.openChat('chat-1')
    vi.advanceTimersByTime(300)
    await flushMicrotasks()

    expect(error).toHaveBeenCalledWith('Saving the window layout failed:', expect.any(Error))
  })
})

describe('the band survives a reload', () => {
  beforeEach(() => {
    resetWindowPaneStoreForTests()
    vi.runOnlyPendingTimers()
    mockSave.mockClear()
  })

  it('opening chats persists the records, their order, the stage and the pointers', () => {
    const { paneActions } = windowPaneStore.getState()
    paneActions.setActiveProject('project-a')
    paneActions.openChat('chat-a')
    paneActions.openChat('chat-b')
    vi.advanceTimersByTime(300)

    const state = windowPaneStore.getState()
    const saved = lastSavedLayout()
    expect(saved.views).toEqual(state.views)
    expect(saved.viewOrder).toEqual(state.viewOrder)
    expect(saved.viewOrder).toHaveLength(2)
    expect(saved.activeViewId).toBe(state.activeViewId)
    expect(saved.activeViewByProject).toEqual({ 'project-a': state.activeViewId })
    expect(saved.stage).toEqual(state.stage)
  })

  it.each([
    ['a reorder ALONE arms the timer — nothing else has to move', 'reorder'],
    ['pinning ALONE arms the timer, and the pin rides on the saved record', 'pin'],
  ])('%s', (_, gesture) => {
    const { paneActions } = windowPaneStore.getState()
    paneActions.openChat('chat-a')
    paneActions.openChat('chat-b')
    vi.advanceTimersByTime(300)
    mockSave.mockClear()
    const [first, second] = windowPaneStore.getState().viewOrder

    const gestures = {
      reorder: () => paneActions.reorderView(second, first, 'before'),
      pin: () => paneActions.pinView(second),
    }
    gestures[gesture as 'reorder' | 'pin']()
    vi.advanceTimersByTime(300)

    expect(mockSave).toHaveBeenCalledTimes(1)
    expect(lastSavedLayout().viewOrder).toEqual([second, first])
    if (gesture === 'pin') expect(lastSavedLayout().views?.[second].pinned).toBe(true)
  })

  it('activeProjectId is deliberately NOT persisted — the route says where now is', () => {
    windowPaneStore.getState().paneActions.setActiveProject('project-a')
    windowPaneStore.getState().paneActions.openChat('chat-a')
    vi.advanceTimersByTime(300)
    expect(lastSavedLayout()).not.toHaveProperty('activeProjectId')
  })
})

describe('pane actions on a fresh store', () => {
  let store: WindowPaneStore

  const paneActions = () => store.getState().paneActions
  const panes = () => store.getState().panes

  function openTab(paneId: string, id: string): void {
    const buffer: EditorContent = {
      id,
      type: 'editor',
      authority: 'workspace',
      path: `src/${id}.ts`,
      name: `${id}.ts`,
      workspaceId: 'test-ws',
      isDirty: false,
      isVirtual: false,
    }
    store.setState((state) => {
      if (!state.buffers.some((b) => b.id === id)) state.buffers.push(buffer)
      return state
    })
    paneActions().addEditorTabToPane(paneId, buffer)
  }

  const bufferById = (id: string) => store.getState().buffers.find((b) => b.id === id)

  beforeEach(() => {
    store = freshWindowPaneStore()
  })

  describe('pane-store bottom pane integration', () => {
    it('moves editor tabs between the root pane and the bottom pane', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      paneActions().moveEditorTabToPane('buffer-a', ROOT_PANE_ID, BOTTOM_PANE_ID)

      expect(panes()[ROOT_PANE_ID]?.editorTabIds).toEqual([])
      expect(panes()[ROOT_PANE_ID]?.editorOpen).toBe(false)
      expect(panes()[BOTTOM_PANE_ID]?.editorTabIds).toEqual(['buffer-a'])
      expect(panes()[BOTTOM_PANE_ID]?.activeEditorTabId).toBe('buffer-a')

      paneActions().moveEditorTabToPane('buffer-a', BOTTOM_PANE_ID, ROOT_PANE_ID)

      expect(panes()[ROOT_PANE_ID]?.editorTabIds).toEqual(['buffer-a'])
      expect(panes()[ROOT_PANE_ID]?.activeEditorTabId).toBe('buffer-a')
      expect(panes()[BOTTOM_PANE_ID]?.editorTabIds).toEqual([])
    })

    it('can split the bottom root like any other pane tree', () => {
      openTab(BOTTOM_PANE_ID, 'buffer-a')
      const newPaneId = paneActions().splitPane(BOTTOM_PANE_ID, 'horizontal')

      expect(newPaneId).not.toBeNull()
      expect(paneActions().getAllPaneGroups().length).toBeGreaterThanOrEqual(2)
      expect(panes()[BOTTOM_PANE_ID]?.editorTabIds).toEqual(['buffer-a'])
    })

    it('preserves an empty source pane when moving the only tab into a new split', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const newPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(newPaneId).not.toBeNull()
      if (!newPaneId) return

      paneActions().moveEditorTabToPane('buffer-a', ROOT_PANE_ID, newPaneId)

      expect(paneActions().getAllPaneGroups().length).toBeGreaterThanOrEqual(2)
      expect(panes()[ROOT_PANE_ID]).toBeDefined()
      expect(panes()[ROOT_PANE_ID]?.editorTabIds).toEqual([])
      expect(panes()[newPaneId]?.editorTabIds).toEqual(['buffer-a'])
    })

    it('falls back to the most recently active remaining pane when closing the active pane', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const rightPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(rightPaneId).not.toBeNull()
      if (!rightPaneId) return

      const bottomPaneId = paneActions().splitPane(rightPaneId, 'vertical')
      expect(bottomPaneId).not.toBeNull()
      if (!bottomPaneId) return

      paneActions().setActivePane(ROOT_PANE_ID)
      paneActions().setActivePane(rightPaneId)
      paneActions().setActivePane(bottomPaneId)
      openTab(bottomPaneId, 'buffer-b')
      paneActions().closePane(bottomPaneId)

      const newActiveId = store.getState().activePaneId
      expect([ROOT_PANE_ID, rightPaneId]).toContain(newActiveId)
      expect(panes()[newActiveId]?.editorTabIds).toContain('buffer-b')
    })

    it('merges editor tabs into the fallback pane when closing an inactive pane', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const rightPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(rightPaneId).not.toBeNull()
      if (!rightPaneId) return

      openTab(rightPaneId, 'buffer-b')
      paneActions().setActivePane(ROOT_PANE_ID)
      paneActions().closePane(rightPaneId)

      const rootPane = paneActions().getPaneById(ROOT_PANE_ID)
      expect(store.getState().activePaneId).toBe(ROOT_PANE_ID)
      expect(rootPane?.editorTabIds).toContain('buffer-a')
      expect(rootPane?.editorTabIds).toContain('buffer-b')
    })

    it('activates a tab and its pane as a single operation', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const rightPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(rightPaneId).not.toBeNull()
      if (!rightPaneId) return

      openTab(rightPaneId, 'buffer-b')
      paneActions().setActivePane(ROOT_PANE_ID)
      paneActions().activateEditorTabInPane(rightPaneId, 'buffer-b')

      expect(store.getState().activePaneId).toBe(rightPaneId)
      expect(store.getState().mostRecentActivePaneIds[0]).toBe(rightPaneId)
      expect(paneActions().getPaneById(rightPaneId)?.activeEditorTabId).toBe('buffer-b')
    })

    it('routes pane-local tab cycling through pane activation metadata', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const rightPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(rightPaneId).not.toBeNull()
      if (!rightPaneId) return

      openTab(rightPaneId, 'buffer-b')
      openTab(rightPaneId, 'buffer-c')
      paneActions().setActivePane(ROOT_PANE_ID)
      paneActions().activateEditorTabInPane(rightPaneId, 'buffer-b')

      paneActions().switchToNextEditorTab(rightPaneId)

      expect(store.getState().activePaneId).toBe(rightPaneId)
      expect(paneActions().getPaneById(rightPaneId)?.activeEditorTabId).toBe('buffer-c')

      paneActions().switchToPreviousEditorTab(rightPaneId)

      expect(store.getState().activePaneId).toBe(rightPaneId)
      expect(paneActions().getPaneById(rightPaneId)?.activeEditorTabId).toBe('buffer-b')
    })

    it('tracks preview and pinned metadata on the tabs a pane holds', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      openTab(ROOT_PANE_ID, 'buffer-b')

      paneActions().setEditorTabPreview(ROOT_PANE_ID, 'buffer-a')

      expect(bufferById('buffer-a')?.isPreview).toBe(true)
      expect(bufferById('buffer-b')?.isPreview).toBe(false)

      paneActions().pinEditorTab(ROOT_PANE_ID, 'buffer-a')
      expect(bufferById('buffer-a')?.isPinned).toBe(true)

      paneActions().unpinEditorTab(ROOT_PANE_ID, 'buffer-a')
      expect(bufferById('buffer-a')?.isPinned).toBe(false)
    })

    it('refuses to mark a tab the pane does not hold', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const rightPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      if (!rightPaneId) return

      paneActions().setEditorTabPreview(rightPaneId, 'buffer-a')

      expect(bufferById('buffer-a')?.isPreview).toBeUndefined()
    })

    it('clears preview metadata wherever a tab is promoted', () => {
      openTab(ROOT_PANE_ID, 'buffer-a')
      const splitPaneId = paneActions().splitPane(ROOT_PANE_ID, 'horizontal')
      expect(splitPaneId).not.toBeNull()
      if (!splitPaneId) return

      openTab(splitPaneId, 'buffer-b')
      paneActions().setEditorTabPreview(ROOT_PANE_ID, 'buffer-a')
      paneActions().setEditorTabPreview(splitPaneId, 'buffer-b')
      expect(bufferById('buffer-a')?.isPreview).toBe(true)
      expect(bufferById('buffer-b')?.isPreview).toBe(true)

      paneActions().clearEditorTabPreviewEverywhere()

      expect(bufferById('buffer-a')?.isPreview).toBe(false)
      expect(bufferById('buffer-b')?.isPreview).toBe(false)
    })
  })
})

const rendersSomething = (paneId: string): boolean => {
  const pane = windowPaneStore.getState().panes[paneId]
  if (!pane?.activeEditorTabId) return false
  return pane.editorTabIds.includes(pane.activeEditorTabId)
}

describe('preview buffers on a fresh store', () => {
  let store: WindowPaneStore

  const bufferById = (id: string) => store.getState().buffers.find((b) => b.id === id)
  const openPreview = (path: string) =>
    store.getState().bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('test-ws', path),
      name: path,
      isPreview: true,
    })

  beforeEach(() => {
    store = freshWindowPaneStore()
  })

  it('marks each preview on the tab, one preview slot per pane', () => {
    const firstPreviewId = openPreview('/workspace/a.ts')
    const rightPaneId = store.getState().paneActions.splitPane(ROOT_PANE_ID, 'horizontal')
    expect(rightPaneId).not.toBeNull()
    if (!rightPaneId) return

    const secondPreviewId = openPreview('/workspace/b.ts')

    const { buffers, paneActions } = store.getState()
    expect(buffers.map((buffer) => buffer.id)).toEqual([firstPreviewId, secondPreviewId])
    expect(paneActions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual([firstPreviewId])
    expect(paneActions.getPaneById(rightPaneId)?.editorTabIds).toEqual([secondPreviewId])
    expect(bufferById(firstPreviewId)?.isPreview).toBe(true)
    expect(bufferById(secondPreviewId)?.isPreview).toBe(true)
  })

  it('clears the preview mark when a preview becomes definite, and a promoted preview can be pinned', () => {
    const previewId = openPreview('/workspace/preview.ts')
    expect(bufferById(previewId)?.isPreview).toBe(true)

    store.getState().bufferActions.promotePreview(previewId)
    store.getState().paneActions.pinEditorTab(ROOT_PANE_ID, previewId)

    expect(bufferById(previewId)?.isPreview).toBe(false)
    expect(bufferById(previewId)?.isPinned).toBe(true)
  })
})

describe('jump navigation — pane membership invariant', () => {
  it('renders the file when it is already a tab in the active pane', () => {
    resetWindowPaneStoreForTests()
    const id = windowPaneStore.getState().bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('w1', '/a.ts'),
      name: 'a.ts',
    })

    windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, id)

    expect(rendersSomething(ROOT_PANE_ID)).toBe(true)
  })

  it('refuses to activate a buffer the pane does not hold instead of blanking the pane', () => {
    resetWindowPaneStoreForTests()
    const id = windowPaneStore.getState().bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('w1', '/a.ts'),
      name: 'a.ts',
    })

    windowPaneStore.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, id)
    windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, id)

    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.activeEditorTabId).not.toBe(id)
    expect(rendersSomething(ROOT_PANE_ID)).toBe(false)
  })

  it('reopening a closed file seats and activates it again', () => {
    resetWindowPaneStoreForTests()
    const spec = {
      type: 'editor' as const,
      doc: workspaceRef('w1', '/a.ts'),
      name: 'a.ts',
    }
    const id = windowPaneStore.getState().bufferActions.openContent(spec)
    windowPaneStore.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, id)
    expect(windowPaneStore.getState().buffers).toEqual([])

    windowPaneStore.getState().bufferActions.openContent(spec)

    expect(rendersSomething(ROOT_PANE_ID)).toBe(true)
  })
})
