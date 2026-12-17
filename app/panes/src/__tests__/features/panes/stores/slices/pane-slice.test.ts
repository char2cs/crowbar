import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { createWindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { workspaceRef } from '@/lib/api/documents'

describe('pane slice', () => {
  it('starts with the empty stage, no views and no project', () => {
    const state = createWindowPaneStore().getState()
    expect(state.activeProjectId).toBeNull()
    expect(state.viewOrder).toEqual([])
    expect(Object.keys(state.panes)).toContain(ROOT_PANE_ID)
  })

  it('keeps one actions object across every state change', () => {
    const store = createWindowPaneStore()
    const before = store.getState().paneActions
    before.openChat('c1')
    expect(store.getState().paneActions).toBe(before)
  })

  it.each([
    ['releases a buffer the moment the last pane lets go of it', false, []],
    ['leaves a buffer another pane still lists', true, 'kept'],
  ])('%s', (_, sharedWithSplit, expected) => {
    const store = createWindowPaneStore()
    const id = store.getState().bufferActions.openContent({
      type: 'editor',
      doc: workspaceRef('ws-1', '/a.ts'),
      name: 'a.ts',
    })
    if (sharedWithSplit) store.getState().paneActions.splitPane(ROOT_PANE_ID, 'horizontal', id)

    store.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, id)

    expect(store.getState().buffers.map((b) => b.id)).toEqual(expected === 'kept' ? [id] : [])
  })
})
