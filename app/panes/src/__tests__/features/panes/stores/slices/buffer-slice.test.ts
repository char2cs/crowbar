import { freshWindowPaneStore } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { describe, it, expect, beforeEach, onTestFinished, vi } from 'vitest'
import { windowPaneStore, type WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { MONACO_LOAD_MS } from '@/__tests__/__fixtures__/editor/documents'
import { ROOT_PANE_ID, BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import { useMarkdownViewStore } from '@/features/editor/markdown/plate/view/markdown-view-store'
import { workspaceRef } from '@/lib/api/document/documents'
import * as openDocumentModule from '@/features/editor/documents/open/open-document'
import { toastManager } from '@/lib/interaction/toast-manager'
import { ApiError } from '@/lib/errors/problem/api-error'

const { killTerminalSession } = vi.hoisted(() => ({
  killTerminalSession: vi.fn(async () => {}),
}))

vi.mock('@/features/terminal/lib/session/kill-terminal-session', () => ({
  killTerminalSession,
}))

const { clearReconnect } = vi.hoisted(() => ({
  clearReconnect: vi.fn(),
}))

vi.mock('@/features/terminal/lib/session/terminal-reconnect-map', () => ({
  clearReconnect,
  saveReconnect: vi.fn(),
  loadReconnect: vi.fn(() => null),
}))

const { killChat, deleteChat } = vi.hoisted(() => ({
  killChat: vi.fn(async () => {}),
  deleteChat: vi.fn(async () => {}),
}))

vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  killChat,
  deleteChat,
}))

const editor = (
  path: string,
  { isPreview, workspaceId = 'w1' }: { isPreview?: boolean; workspaceId?: string } = {},
) => ({
  type: 'editor' as const,
  doc: workspaceRef(workspaceId, path),
  name: path.split('/').pop() ?? path,
  isPreview,
})

function closeTab(store: WindowPaneStore, paneId: string, id: string): void {
  store.getState().paneActions.removeEditorTabFromPane(paneId, id)
  store.getState().bufferActions.closeBuffer(id)
}

describe('buffer-slice', () => {
  let store: WindowPaneStore
  beforeEach(() => {
    store = freshWindowPaneStore()
  })

  it('starts empty', () => {
    expect(store.getState().buffers).toHaveLength(0)
  })

  it('openContent creates an editor buffer and returns its id', () => {
    const id = store.getState().bufferActions.openContent(editor('/src/index.ts'))
    expect(id).toBeTruthy()
    expect(store.getState().buffers).toHaveLength(1)
    const buf = store.getState().buffers[0]
    expect(buf.type).toBe('editor')
    expect(buf.path).toBe('/src/index.ts')
    expect(buf.id).toBe(id)
  })

  it('openContent with the same path returns the existing buffer id', () => {
    const id1 = store.getState().bufferActions.openContent(editor('/src/index.ts'))
    const id2 = store.getState().bufferActions.openContent(editor('/src/index.ts'))
    expect(id1).toBe(id2)
    expect(store.getState().buffers).toHaveLength(1)
  })

  it('openContent keeps one buffer per document: workspace, other workspace and host', () => {
    const { openContent } = store.getState().bufferActions
    const ids = [
      openContent(editor('/src/index.ts')),
      openContent(editor('/src/index.ts', { workspaceId: 'w2' })),
      openContent({
        type: 'editor',
        doc: { authority: 'host', path: '/src/index.ts' },
        name: 'index.ts',
      }),
    ]
    expect(new Set(ids).size).toBe(3)
    expect(store.getState().buffers.map((b) => b.type === 'editor' && b.authority)).toEqual([
      'workspace',
      'workspace',
      'host',
    ])
  })

  it('openContent seats the new tab in the focused pane by default', () => {
    const id = store.getState().bufferActions.openContent(editor('/src/index.ts'))
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([id])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(id)
  })

  it('openContent lands in the pane it names, whatever has focus', () => {
    const id = store
      .getState()
      .bufferActions.openContent(editor('/src/index.ts'), { paneId: BOTTOM_PANE_ID })
    expect(store.getState().activePaneId).toBe(ROOT_PANE_ID)
    expect(store.getState().panes[BOTTOM_PANE_ID].editorTabIds).toEqual([id])
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([])
  })

  it('openContent into a pane that does not exist creates nothing', () => {
    expect(
      store.getState().bufferActions.openContent(editor('/a.ts'), { paneId: 'no-such-pane' }),
    ).toBe('')
    expect(store.getState().buffers).toEqual([])
  })

  it('opening an already-open terminal reveals its pane instead of adding a copy', () => {
    const { bufferActions } = store.getState()
    const id = bufferActions.openContent(
      { type: 'terminal', sessionId: 'sess-1', name: 'Terminal 1', workspaceId: 'w1' },
      { paneId: BOTTOM_PANE_ID },
    )

    const again = bufferActions.openContent({
      type: 'terminal',
      sessionId: 'sess-1',
      name: 'Terminal 1',
      workspaceId: 'w1',
    })

    expect(again).toBe(id)
    expect(store.getState().activePaneId).toBe(BOTTOM_PANE_ID)
    expect(store.getState().panes[BOTTOM_PANE_ID].activeEditorTabId).toBe(id)
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([])
  })

  it('openNewTab no longer exists — a pane with no tabs shows its own empty state for free', () => {
    expect(
      (store.getState().bufferActions as unknown as Record<string, unknown>).openNewTab,
    ).toBeUndefined()
  })

  it('openContent opens a New Tab page as a real, virtual tab named New Tab', () => {
    const id = store.getState().bufferActions.openContent({ type: 'newTabPage', workspaceId: 'w1' })
    expect(store.getState().buffers).toEqual([
      expect.objectContaining({ id, type: 'newTabPage', name: 'New Tab', workspaceId: 'w1' }),
    ])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(id)
  })

  it('a second New Tab in the same pane focuses the first instead of stacking', () => {
    const { bufferActions } = store.getState()
    const first = bufferActions.openContent({ type: 'newTabPage', workspaceId: 'ws-test' })
    const other = bufferActions.openContent(editor('/a.ts'))
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(other)

    expect(bufferActions.openContent({ type: 'newTabPage', workspaceId: 'ws-test' })).toBe(first)
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([first, other])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(first)
  })

  it('each pane gets its own New Tab', () => {
    const { bufferActions } = store.getState()
    const root = bufferActions.openContent({ type: 'newTabPage', workspaceId: 'ws-test' })
    const bottom = bufferActions.openContent(
      { type: 'newTabPage', workspaceId: 'ws-test' },
      { paneId: BOTTOM_PANE_ID },
    )
    expect(bottom).not.toBe(root)
    expect(store.getState().panes[BOTTOM_PANE_ID].editorTabIds).toEqual([bottom])
  })

  it('content chosen on a New Tab takes its place in the strip and the tab is released', () => {
    const { bufferActions } = store.getState()
    const before = bufferActions.openContent(editor('/a.ts'))
    const page = bufferActions.openContent({ type: 'newTabPage', workspaceId: 'ws-test' })
    const after = bufferActions.openContent(editor('/b.ts'))
    store.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, page)

    const term = bufferActions.openContent(
      { type: 'terminal', workspaceId: 'ws-test' },
      { paneId: ROOT_PANE_ID, replaceTabId: page },
    )

    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([before, term, after])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(term)
    expect(store.getState().buffers.some((b) => b.id === page)).toBe(false)
  })

  it('choosing something already open on a New Tab focuses it and drops the New Tab', () => {
    const { bufferActions } = store.getState()
    const file = bufferActions.openContent(editor('/a.ts'))
    const page = bufferActions.openContent({ type: 'newTabPage', workspaceId: 'ws-test' })

    expect(bufferActions.openContent(editor('/a.ts'), { replaceTabId: page })).toBe(file)
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual([file])
    expect(store.getState().panes[ROOT_PANE_ID].activeEditorTabId).toBe(file)
    expect(store.getState().buffers.map((b) => b.id)).toEqual([file])
  })

  it('openContent creates an empty browser tab per call and never dedups', () => {
    const { bufferActions } = store.getState()
    const a = bufferActions.openContent({ type: 'browser', workspaceId: 'ws-test' })
    const b = bufferActions.openContent({ type: 'browser', workspaceId: 'ws-test' })
    expect(a).not.toBe(b)
    expect(a).toMatch(/^[A-Za-z0-9_-]+$/)
    expect(store.getState().buffers[0]).toMatchObject({ type: 'browser', url: '', name: 'Browser' })
  })

  it.each([
    ['without a page', undefined, { url: '', name: 'Browser' }],
    [
      'on the given page, named for its host',
      'https://example.com/home',
      { url: 'https://example.com/home', name: 'example.com' },
    ],
  ])('openContent opens a browser tab %s', (_, url, expected) => {
    store.getState().bufferActions.openContent({ type: 'browser', url, workspaceId: 'ws-test' })
    expect(store.getState().buffers[0]).toMatchObject({ type: 'browser', ...expected })
  })

  it('setBrowserLocation keeps the stored url and the tab name in step', () => {
    const { bufferActions } = store.getState()
    const id = bufferActions.openContent({ type: 'browser', workspaceId: 'ws-test' })
    bufferActions.setBrowserLocation(id, { url: 'https://example.com/a' })
    expect(store.getState().buffers[0]).toMatchObject({
      url: 'https://example.com/a',
      name: 'example.com',
    })
    bufferActions.setBrowserLocation(id, { title: 'Example Domain' })
    expect(store.getState().buffers[0]).toMatchObject({
      url: 'https://example.com/a',
      title: 'Example Domain',
      name: 'Example Domain',
    })
  })

  it('closing a tab removes its buffer from the list', () => {
    const id = store.getState().bufferActions.openContent(editor('/a.ts'))
    closeTab(store, ROOT_PANE_ID, id)
    expect(store.getState().buffers).toHaveLength(0)
  })

  it('closeBuffer leaves a buffer a pane still lists alone', () => {
    const id = store.getState().bufferActions.openContent(editor('/a.ts'))
    store.getState().bufferActions.closeBuffer(id)
    expect(store.getState().buffers.map((b) => b.id)).toEqual([id])
  })

  it('closing a tab releases the buffer’s markdown view preference', () => {
    const id = store.getState().bufferActions.openContent(editor('/notes.md'))
    useMarkdownViewStore.getState().setView(id, 'source')
    expect(useMarkdownViewStore.getState().views[id]).toBe('source')

    closeTab(store, ROOT_PANE_ID, id)

    expect(useMarkdownViewStore.getState().views).toEqual({})
  })

  it('closing a terminal tab kills the backend PTY session', async () => {
    killTerminalSession.mockClear()
    const id = store.getState().bufferActions.openContent({
      type: 'terminal',
      sessionId: 'sess-9',
      name: 'Terminal 1',
      workspaceId: 'w1',
    })
    closeTab(store, ROOT_PANE_ID, id)
    expect(store.getState().buffers).toHaveLength(0)
    await vi.waitFor(() => expect(killTerminalSession).toHaveBeenCalledWith('sess-9'))
  })

  it('closing a terminal tab clears its reconnect map entry', async () => {
    clearReconnect.mockClear()
    const id = store.getState().bufferActions.openContent({
      type: 'terminal',
      sessionId: 'sess-reconnect',
      name: 'Terminal 2',
      workspaceId: 'ws-99',
    })
    closeTab(store, ROOT_PANE_ID, id)
    await vi.waitFor(() => expect(clearReconnect).toHaveBeenCalledWith('ws-99', 'sess-reconnect'))
  })

  it('closing a non-terminal tab kills no PTY', async () => {
    killTerminalSession.mockClear()
    const id = store.getState().bufferActions.openContent(editor('/x.ts'))
    closeTab(store, ROOT_PANE_ID, id)
    await vi.dynamicImportSettled()
    expect(killTerminalSession).not.toHaveBeenCalled()
  })

  it('closing a terminal tab does not stop an agent CLI', async () => {
    killChat.mockClear()
    const id = store.getState().bufferActions.openContent({
      type: 'terminal',
      sessionId: 'sess-term',
      name: 'Terminal 1',
      workspaceId: 'w1',
    })
    closeTab(store, ROOT_PANE_ID, id)
    await vi.waitFor(() => expect(killTerminalSession).toHaveBeenCalledWith('sess-term'))
    expect(killChat).not.toHaveBeenCalled()
  })

  it(
    'reopening a closed host document brings it back as a host document',
    async () => {
      const echo = vi.fn(async (url: string) => {
        const q = new URL(url, 'http://daemon').searchParams
        const ref = q.has('workspace')
          ? { authority: 'workspace', workspaceId: q.get('workspace'), path: q.get('path') }
          : { authority: 'host', path: q.get('path') }
        return new Response(JSON.stringify({ success: true, data: { ...ref, content: 'hi' } }))
      })
      vi.stubGlobal('fetch', echo)
      onTestFinished(() => void vi.unstubAllGlobals())
      resetWindowPaneStoreForTests()
      const doc = { authority: 'host' as const, path: '/tmp/s5/notes.md' }
      const { bufferActions, activePaneId } = windowPaneStore.getState()
      const id = bufferActions.openContent({ type: 'editor', doc, name: 'notes.md' })
      closeTab(windowPaneStore, activePaneId, id)

      windowPaneStore.getState().bufferActions.reopenLastClosedBuffer()

      await vi.waitFor(
        () =>
          expect(windowPaneStore.getState().buffers).toEqual([
            expect.objectContaining({ authority: 'host', path: doc.path, workspaceId: '' }),
          ]),
        { timeout: MONACO_LOAD_MS },
      )
    },
    MONACO_LOAD_MS,
  )

  it('a failed reopen reports why', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    const open = vi
      .spyOn(openDocumentModule, 'openDocument')
      .mockRejectedValue(new ApiError('daemon unreachable', 500))
    onTestFinished(() => {
      open.mockRestore()
      toastAdd.mockRestore()
    })
    resetWindowPaneStoreForTests()
    const { bufferActions, activePaneId } = windowPaneStore.getState()
    const id = bufferActions.openContent(editor('/gone.ts'))
    closeTab(windowPaneStore, activePaneId, id)

    windowPaneStore.getState().bufferActions.reopenLastClosedBuffer()

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Reopen the closed tab',
          description: 'daemon unreachable',
        }),
      ),
    )
  })

  it('preview flag is set when isPreview is true', () => {
    const id = store.getState().bufferActions.openContent(editor('/b.ts', { isPreview: true }))
    expect(store.getState().bufferActions.getBufferById(id)?.isPreview).toBe(true)
  })

  it('pin toggles isPinned on the buffer', () => {
    const id = store.getState().bufferActions.openContent(editor('/c.ts'))
    store.getState().bufferActions.pinBuffer(id)
    expect(store.getState().bufferActions.getBufferById(id)?.isPinned).toBe(true)
    store.getState().bufferActions.unpinBuffer(id)
    expect(store.getState().bufferActions.getBufferById(id)?.isPinned).toBe(false)
  })

  describe('promotePreview', () => {
    it('clears the preview flag on every buffer', () => {
      const { bufferActions } = store.getState()
      const id = bufferActions.openContent(editor('/src/a.ts', { isPreview: true }))
      const other = bufferActions.openContent(editor('/src/b.ts', { isPreview: true }), {
        paneId: BOTTOM_PANE_ID,
      })
      bufferActions.promotePreview(id)
      expect(bufferActions.getBufferById(id)?.isPreview).toBe(false)
      expect(bufferActions.getBufferById(other)?.isPreview).toBe(false)
    })

    it('does nothing when buffer id is not found', () => {
      const before = store.getState()
      store.getState().bufferActions.promotePreview('nonexistent-id')
      expect(store.getState()).toBe(before)
    })
  })

  describe('sole editor tab closeability', () => {
    it('the sole editor tab in a pane is marked uncloseable', () => {
      const id = store.getState().bufferActions.openContent(editor('/test/foo.ts'))
      expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toHaveLength(1)
      expect(store.getState().bufferActions.getBufferById(id)?.isUncloseable).toBe(true)
    })

    it('adding a second tab clears isUncloseable on both tabs', () => {
      const { bufferActions } = store.getState()
      const first = bufferActions.openContent(editor('/test/foo.ts'))
      expect(bufferActions.getBufferById(first)?.isUncloseable).toBe(true)
      const second = bufferActions.openContent(editor('/test/bar.ts'))
      expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toHaveLength(2)
      expect(bufferActions.getBufferById(first)?.isUncloseable).toBe(false)
      expect(bufferActions.getBufferById(second)?.isUncloseable).toBe(false)
    })

    it('removing tabs down to one marks that tab as uncloseable again', () => {
      const { bufferActions, paneActions } = store.getState()
      const first = bufferActions.openContent(editor('/test/foo.ts'))
      const second = bufferActions.openContent(editor('/test/bar.ts'))
      paneActions.removeEditorTabFromPane(ROOT_PANE_ID, first)
      expect(bufferActions.getBufferById(second)?.isUncloseable).toBe(true)
    })

    it('moveEditorTabToPane syncs isUncloseable on both source and destination panes', () => {
      const { bufferActions, paneActions } = store.getState()
      const stay = bufferActions.openContent(editor('/test/stay.ts'))
      const move = bufferActions.openContent(editor('/test/move.ts'))
      const inB = bufferActions.openContent(editor('/test/b1.ts'), { paneId: BOTTOM_PANE_ID })
      expect(bufferActions.getBufferById(inB)?.isUncloseable).toBe(true)
      expect(bufferActions.getBufferById(stay)?.isUncloseable).toBe(false)

      paneActions.moveEditorTabToPane(move, ROOT_PANE_ID, BOTTOM_PANE_ID)

      expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toHaveLength(1)
      expect(store.getState().panes[BOTTOM_PANE_ID].editorTabIds).toHaveLength(2)
      expect(bufferActions.getBufferById(stay)?.isUncloseable).toBe(true)
      expect(bufferActions.getBufferById(inB)?.isUncloseable).toBe(false)
      expect(bufferActions.getBufferById(move)?.isUncloseable).toBe(false)
    })

    it('a sole editor tab in a pane that is part of a split stays closeable', () => {
      const { bufferActions, paneActions } = store.getState()
      const paneB = paneActions.splitPane(ROOT_PANE_ID, 'horizontal')!
      const id = bufferActions.openContent(editor('/test/split-tab.ts'), { paneId: paneB })
      expect(store.getState().panes[paneB].editorTabIds).toHaveLength(1)
      expect(bufferActions.getBufferById(id)?.isUncloseable).toBe(false)
    })
  })
})

function openEditor(store: WindowPaneStore, name: string, wsId = 'test-ws'): string {
  return store.getState().bufferActions.openContent({
    type: 'editor',
    doc: workspaceRef(wsId, `/${name}`),
    name,
  })
}

const bufferNames = (store: WindowPaneStore) => store.getState().buffers.map((b) => b.name)

describe('buffer slice auto-eviction', () => {
  const cappedStore = (maxOpenTabs: number) => {
    const store = freshWindowPaneStore()
    store.setState({ maxOpenTabs })
    return store
  }

  it('evicts least-recent non-protected buffer when at maxOpenTabs', () => {
    const store = cappedStore(2)
    const idA = openEditor(store, 'a.ts')
    openEditor(store, 'b.ts')
    expect(store.getState().buffers).toHaveLength(2)

    openEditor(store, 'c.ts')
    expect(store.getState().buffers).toHaveLength(2)
    expect(bufferNames(store)).not.toContain('a.ts')
    expect(bufferNames(store)).toContain('c.ts')
    expect(store.getState().panes[ROOT_PANE_ID]?.editorTabIds).not.toContain(idA)
  })

  it('never evicts pinned buffers', () => {
    const store = cappedStore(2)
    store.getState().bufferActions.pinBuffer(openEditor(store, 'a.ts'))
    openEditor(store, 'b.ts')
    openEditor(store, 'c.ts')
    expect(bufferNames(store)).toContain('a.ts')
    expect(bufferNames(store)).not.toContain('b.ts')
  })

  it('never evicts terminal or agent buffers', () => {
    const store = cappedStore(2)
    store.getState().bufferActions.openContent({ type: 'terminal', workspaceId: 'test-ws' })
    openEditor(store, 'a.ts')
    openEditor(store, 'b.ts')
    expect(store.getState().buffers.map((b) => b.type)).toContain('terminal')
    expect(bufferNames(store)).not.toContain('a.ts')
  })

  it('does not evict a buffer belonging to a DIFFERENT workspace at the cap', () => {
    const store = cappedStore(2)
    openEditor(store, 'a.ts', 'ws-a')
    openEditor(store, 'x.ts', 'ws-b')
    openEditor(store, 'b.ts', 'ws-a')
    expect(bufferNames(store)).toEqual(expect.arrayContaining(['a.ts', 'b.ts', 'x.ts']))
  })

  it('never auto-evicts a DIRTY buffer, even when it is the only otherwise-eligible candidate', () => {
    const store = cappedStore(2)
    const idA = openEditor(store, 'a.ts')
    openEditor(store, 'b.ts')
    store.setState((s) => {
      s.buffers = s.buffers.map((b) =>
        b.id === idA && b.type === 'editor' ? { ...b, isDirty: true } : b,
      )
      return s
    })

    openEditor(store, 'c.ts')

    expect(bufferNames(store)).toEqual(expect.arrayContaining(['a.ts', 'c.ts']))
  })

  it('proceeds with buffer creation when no evictable buffer exists (all protected or pinned)', () => {
    const store = cappedStore(1)
    store.getState().bufferActions.openContent({ type: 'terminal', workspaceId: 'test-ws' })
    expect(store.getState().buffers).toHaveLength(1)

    openEditor(store, 'a.ts')
    expect(store.getState().buffers).toHaveLength(2)
    expect(store.getState().buffers.map((b) => b.type)).toContain('terminal')
    expect(bufferNames(store)).toContain('a.ts')
  })
})
