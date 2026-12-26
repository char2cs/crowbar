import { beforeEach, describe, expect, it } from 'vitest'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { seatTab } from '@/__tests__/__fixtures__/panes/view-state'

const BUFFER_A = {
  id: 'buffer-a',
  type: 'editor' as const,
  authority: 'workspace' as const,
  path: '/buffer-a.ts',
  name: 'buffer-a.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'test-ws',
}

const withBuffer = (buffer: typeof BUFFER_A) => (state: WindowPaneState) => {
  state.buffers.push(buffer)
  return state
}

describe('pane buffer actions', () => {
  beforeEach(() => {
    resetWindowPaneStoreForTests()
  })

  it('adds a missing buffer to an existing pane', async () => {
    const { ensureBufferInPane } = await import('@/features/panes/lib/buffer/pane-buffer-actions')
    windowPaneStore.setState(withBuffer(BUFFER_A))

    expect(ensureBufferInPane(ROOT_PANE_ID, 'buffer-a')).toBe(ROOT_PANE_ID)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).toEqual(['buffer-a'])
    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('activates existing buffers without duplicating them', async () => {
    const { ensureBufferInPane } = await import('@/features/panes/lib/buffer/pane-buffer-actions')
    const paneActions = windowPaneStore.getState().paneActions

    seatTab(windowPaneStore, ROOT_PANE_ID, {
      id: 'buffer-a',
      type: 'editor',
      name: 'a.ts',
      workspaceId: 'test-ws',
    })
    seatTab(windowPaneStore, ROOT_PANE_ID, {
      id: 'buffer-b',
      type: 'editor',
      name: 'b.ts',
      workspaceId: 'test-ws',
    })

    expect(ensureBufferInPane(ROOT_PANE_ID, 'buffer-a')).toBe(ROOT_PANE_ID)
    expect(paneActions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['buffer-a', 'buffer-b'])
    expect(paneActions.getPaneById(ROOT_PANE_ID)?.activeEditorTabId).toBe('buffer-a')
  })

  it.each([
    [
      'does nothing when the buffer does not exist anywhere',
      ROOT_PANE_ID,
      'ghost-buffer',
      ROOT_PANE_ID,
    ],
    ['returns null for missing panes', 'missing-pane', 'buffer-a', null],
  ])('%s', async (_, paneId, bufferId, expected) => {
    const { ensureBufferInPane } = await import('@/features/panes/lib/buffer/pane-buffer-actions')

    expect(ensureBufferInPane(paneId, bufferId)).toBe(expected)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).toEqual([])
  })
})
