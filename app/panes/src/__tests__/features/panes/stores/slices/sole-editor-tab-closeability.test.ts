import { beforeEach, describe, expect, it } from 'vitest'
import { createWindowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { workspaceRef } from '@/lib/api/documents'

const editor = (path: string) => ({
  type: 'editor' as const,
  doc: workspaceRef('w1', path),
  name: path,
})

describe('sole editor tab closeability', () => {
  let store: WindowPaneStore

  beforeEach(() => {
    store = createWindowPaneStore()
  })

  it('keeps the last tab of a pane without a chat from being closed', () => {
    const id = store.getState().bufferActions.openContent(editor('/a.ts'))
    expect(store.getState().bufferActions.getBufferById(id)?.isUncloseable).toBe(true)
  })

  it('lets a second tab and the first one close once the pane holds two', () => {
    const first = store.getState().bufferActions.openContent(editor('/a.ts'))
    const second = store.getState().bufferActions.openContent(editor('/b.ts'))
    expect(store.getState().bufferActions.getBufferById(first)?.isUncloseable).toBe(false)
    expect(store.getState().bufferActions.getBufferById(second)?.isUncloseable).toBe(false)
  })

  it('lets the last tab close again after the other one is removed', () => {
    const first = store.getState().bufferActions.openContent(editor('/a.ts'))
    const second = store.getState().bufferActions.openContent(editor('/b.ts'))
    store.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, second)
    expect(store.getState().bufferActions.getBufferById(first)?.isUncloseable).toBe(true)
  })
})
