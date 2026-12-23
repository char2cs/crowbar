import { describe, it, expect, afterEach, vi } from 'vitest'
import type * as Monaco from 'monaco-editor'
import { ROOT_PANE_ID, BOTTOM_PANE_ID } from '@/features/panes/lib/pane-constants'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { workspaceRef } from '@/lib/api/document/documents'
import { showingLayout } from '@/features/panes/lib/view/view-state'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { editorTab, makePaneOnlyStore } from '@/__tests__/__fixtures__/panes/view-state'

type Buf = { id: string; type: string; workspaceId: string; [k: string]: unknown }
const withBuffers = (buffers: Buf[]) => {
  const store = makePaneOnlyStore({ buffers, closedBuffersHistory: [] })
  store.setState((s) => {
    s.panes[ROOT_PANE_ID].editorTabIds = buffers.map((b) => b.id)
    s.panes[ROOT_PANE_ID].activeEditorTabId = buffers[0]?.id ?? null
    return s
  })
  return store
}

describe('editor tabs in a pane', () => {
  it('addEditorTabToPane adds, activates and opens the editor view', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    const pane = actions.getPaneById(ROOT_PANE_ID)
    expect(pane?.editorTabIds).toContain('tab-1')
    expect(pane?.activeEditorTabId).toBe('tab-1')
    expect(pane?.editorOpen).toBe(true)
  })

  it('does not reopen a split the user toggled off once the pane holds a tab', () => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    store.setState((s) => {
      s.panes[ROOT_PANE_ID].editorOpen = false
    })
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-2'))
    const pane = actions.getPaneById(ROOT_PANE_ID)
    expect(pane?.editorTabIds).toEqual(['tab-1', 'tab-2'])
    expect(pane?.activeEditorTabId).toBe('tab-2')
    expect(pane?.editorOpen).toBe(false)
  })

  it('activateChatInPane selects the chat without clearing activeEditorTabId', () => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    actions.openChat('chat-1')
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    expect(actions.getPaneById(ROOT_PANE_ID)?.chatSelected).toBe(false)

    actions.activateChatInPane(ROOT_PANE_ID)

    const pane = actions.getPaneById(ROOT_PANE_ID)
    expect(pane?.chatSelected).toBe(true)
    expect(pane?.activeEditorTabId).toBe('tab-1')
    expect(pane?.editorOpen).toBe(true)
    expect(store.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('activateEditorTabInPane clears chatSelected', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.openChat('chat-1')
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    actions.activateChatInPane(ROOT_PANE_ID)
    actions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-1')
    expect(actions.getPaneById(ROOT_PANE_ID)?.chatSelected).toBe(false)
  })

  it('removeEditorTabFromPane removes the tab and closes the view with the last one', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-2'))
    actions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-1')
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['tab-2'])
    actions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-2')
    const pane = actions.getPaneById(ROOT_PANE_ID)
    expect(pane?.editorTabIds).toEqual([])
    expect(pane?.activeEditorTabId).toBeNull()
    expect(pane?.editorOpen).toBe(false)
  })

  it('closing the active tab activates the ADJACENT tab (right, else left)', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    for (const id of ['tab-1', 'tab-2', 'tab-3'])
      actions.addEditorTabToPane(ROOT_PANE_ID, editorTab(id))
    const activeOf = () => actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId
    actions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-2')
    actions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-2')
    expect(activeOf()).toBe('tab-3')
    actions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-3')
    expect(activeOf()).toBe('tab-1')
    actions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-1')
    expect(activeOf()).toBeNull()
  })

  it('refuses a tab that names no buffer — a tab id always names content', () => {
    const store = withBuffers([{ id: 'tab-real', type: 'terminal', workspaceId: 'ws-test' }])
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-ghost', 'terminal'))
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['tab-real'])
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('tab-real')
  })

  it('the last pane letting go of a buffer releases it', () => {
    const store = withBuffers([
      { id: 'a', type: 'terminal', workspaceId: 'ws-test' },
      { id: 'b', type: 'terminal', workspaceId: 'ws-test' },
    ])
    store.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'a')
    expect(store.getState().buffers.map((b) => b.id)).toEqual(['b'])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe('b')
  })

  it.each([
    ['losing the last tab collapses a chatless split pane out of the layout', null],
    ['a pane holding a chat keeps its place when its last tab closes', 'chat-1'],
  ])('%s', (_, chatId) => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    if (chatId) actions.openChat(chatId)
    const paneId = chatId ? ROOT_PANE_ID : actions.splitPane(ROOT_PANE_ID, 'horizontal', 'tab-1')!
    if (chatId) actions.addEditorTabToPane(paneId, editorTab('tab-1'))

    actions.removeEditorTabFromPane(paneId, 'tab-1')

    if (chatId) {
      expect(actions.getPaneById(paneId)?.chatId).toBe(chatId)
      return
    }
    expect(actions.getPaneById(paneId)).toBeNull()
    expect(getAllLeafIds(showingLayout(store.getState()))).toEqual([ROOT_PANE_ID])
  })
})

describe('bottom tray tabs', () => {
  it('add / activate / remove work on the bottom pane', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('tab-1', 'terminal'))
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('tab-2', 'terminal'))
    actions.activateEditorTabInPane(BOTTOM_PANE_ID, 'tab-1')
    expect(actions.getPaneById(BOTTOM_PANE_ID)?.activeEditorTabId).toBe('tab-1')
    actions.removeEditorTabFromPane(BOTTOM_PANE_ID, 'tab-1')
    expect(actions.getPaneById(BOTTOM_PANE_ID)?.editorTabIds).toEqual(['tab-2'])
    expect(actions.getPaneByEditorTabId('tab-2')?.id).toBe(BOTTOM_PANE_ID)
  })

  it('moveEditorTabToPane moves a tab across trees (bottom -> stage)', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('tab-x', 'terminal'))
    actions.moveEditorTabToPane('tab-x', BOTTOM_PANE_ID, ROOT_PANE_ID)
    const root = actions.getPaneById(ROOT_PANE_ID)
    expect(root?.editorTabIds).toContain('tab-x')
    expect(root?.activeEditorTabId).toBe('tab-x')
    expect(root?.editorOpen).toBe(true)
    const bottom = actions.getPaneById(BOTTOM_PANE_ID)
    expect(bottom?.editorTabIds).toEqual([])
    expect(bottom?.editorOpen).toBe(false)
  })
})

describe('reorder / preview / pinned / cycling', () => {
  it('reorderEditorTabs moves a tab to the target index; unknown tab is a no-op', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    for (const id of ['a', 'b', 'c']) actions.addEditorTabToPane(ROOT_PANE_ID, editorTab(id))
    actions.reorderEditorTabs(ROOT_PANE_ID, 'a', 2)
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['b', 'c', 'a'])
    actions.reorderEditorTabs(ROOT_PANE_ID, 'missing', 0)
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['b', 'c', 'a'])
  })

  it('setEditorTabPreview marks exactly one preview per pane', () => {
    const store = withBuffers([
      { id: 'a', type: 'editor', authority: 'workspace', isPreview: false, workspaceId: 'ws-test' },
      { id: 'b', type: 'editor', authority: 'workspace', isPreview: false, workspaceId: 'ws-test' },
    ])
    const actions = store.getState().paneActions
    const preview = (id: string) => store.getState().buffers.find((b) => b.id === id)?.isPreview
    actions.setEditorTabPreview(ROOT_PANE_ID, 'a')
    expect([preview('a'), preview('b')]).toEqual([true, false])
    actions.setEditorTabPreview(ROOT_PANE_ID, 'b')
    expect([preview('a'), preview('b')]).toEqual([false, true])
  })

  it('pinEditorTab sets isPinned; clearEditorTabPreviewEverywhere clears every pane', () => {
    const store = withBuffers([
      {
        id: 'a',
        type: 'editor',
        authority: 'workspace',
        isPinned: false,
        isPreview: true,
        workspaceId: 'ws-test',
      },
      { id: 'b', type: 'editor', authority: 'workspace', isPreview: true, workspaceId: 'ws-test' },
    ])
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('a'))
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('b'))
    actions.pinEditorTab(ROOT_PANE_ID, 'a')
    expect(store.getState().buffers.find((b) => b.id === 'a')?.isPinned).toBe(true)
    actions.clearEditorTabPreviewEverywhere()
    expect(store.getState().buffers.every((b) => b.isPreview === false)).toBe(true)
  })

  it('switchToNext/PreviousEditorTab cycle and wrap; a no-op with fewer than two tabs', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.switchToNextEditorTab(ROOT_PANE_ID)
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBeNull()
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('a'))
    actions.switchToNextEditorTab(ROOT_PANE_ID)
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('a')
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('b'))
    actions.activateEditorTabInPane(ROOT_PANE_ID, 'a')
    actions.switchToNextEditorTab(ROOT_PANE_ID)
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('b')
    actions.switchToNextEditorTab(ROOT_PANE_ID)
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('a')
    actions.switchToPreviousEditorTab(ROOT_PANE_ID)
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('b')
  })
})

describe('activateEditorTabInPane only activates a tab the pane holds', () => {
  it('ignores an id the pane does not hold, including one in another pane', () => {
    const actions = makePaneOnlyStore().getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-1'))
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('tab-elsewhere'))
    actions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-gone')
    actions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-elsewhere')
    expect(actions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('tab-1')
  })
})

describe('editor model release', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  async function storeWithHost() {
    const closeBuffer = vi.fn()
    const release = vi.fn()
    const host = await import('@/features/editor/host/editor-host')
    vi.spyOn(host, 'getEditorHost').mockReturnValue({
      manager: { closeBuffer },
      documents: { release },
    } as unknown as ReturnType<typeof host.getEditorHost>)
    const store = withBuffers([
      {
        id: 'tab-ed',
        type: 'editor',
        authority: 'workspace',
        path: '/src/a.ts',
        workspaceId: 'ws-test',
      },
    ])
    return { store, closeBuffer, release }
  }

  it('removeEditorTabFromPane releases the model for that pane (paneId + document uri)', async () => {
    const { store, closeBuffer, release } = await storeWithHost()
    store.getState().paneActions.addEditorTabToPane(ROOT_PANE_ID, editorTab('tab-ed'))
    store.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-ed')
    const uri = documentUri(workspaceRef('ws-test', '/src/a.ts'))
    expect(closeBuffer).toHaveBeenCalledWith(ROOT_PANE_ID, uri)
    expect(release).toHaveBeenCalledWith(uri)
  })

  it('does not release for a pane that never held the tab', async () => {
    const { store, closeBuffer } = await storeWithHost()
    store.getState().paneActions.removeEditorTabFromPane(BOTTOM_PANE_ID, 'tab-ed')
    expect(closeBuffer).not.toHaveBeenCalled()
  })
  it('a moved tab keeps its model, which is disposed once its last holder closes it', async () => {
    const { loadEditorHost } = await import('@/features/editor/host/editor-host')
    const { manager, documents } = await loadEditorHost()
    const store = withBuffers([TAB_ED_BUFFER])
    const uri = documentUri(workspaceRef('ws-test', '/src/a.ts'))
    documents.open(workspaceRef('ws-test', '/src/a.ts'), 'typescript', 'a')
    const panes = [ROOT_PANE_ID, BOTTOM_PANE_ID]
    for (const paneId of panes) manager.mountPane(paneId, document.createElement('div'))
    const showActive = () => showActiveTab(store, manager, panes, uri)
    showActive()
    const unsubscribe = store.subscribe(showActive)
    try {
      const model = documents.get(uri)

      store.getState().paneActions.moveEditorTabToPane('tab-ed', ROOT_PANE_ID, BOTTOM_PANE_ID)
      expect(documents.get(uri)).toBe(model)
      const shown = manager.getRawEditor(BOTTOM_PANE_ID) as Monaco.editor.ICodeEditor
      const monacoModel = shown.getModel()!

      store.getState().paneActions.removeEditorTabFromPane(BOTTOM_PANE_ID, 'tab-ed')
      expect(documents.get(uri)).toBeNull()
      expect(monacoModel.isDisposed()).toBe(true)
    } finally {
      unsubscribe()
      for (const paneId of panes) manager.unmountPane(paneId)
    }
  }, 120000)
})

const TAB_ED_BUFFER: Buf = {
  id: 'tab-ed',
  type: 'editor',
  authority: 'workspace',
  path: '/src/a.ts',
  workspaceId: 'ws-test',
}

function showActiveTab(
  store: ReturnType<typeof withBuffers>,
  manager: { showBuffer: (paneId: string, uri: string) => void },
  panes: string[],
  uri: string,
) {
  const isActive = (paneId: string) =>
    store.getState().panes[paneId]?.activeEditorTabId === 'tab-ed'
  for (const paneId of panes.filter(isActive)) manager.showBuffer(paneId, uri)
}
