import { beforeEach, describe, expect, it } from 'vitest'
import { freshWindowPaneStore } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { workspaceRef } from '@/lib/api/document/documents'

const editor = (path: string) => ({
  type: 'editor' as const,
  doc: workspaceRef('w1', path),
  name: path,
})

describe('sole editor tab closeability', () => {
  let store: WindowPaneStore

  beforeEach(() => {
    store = freshWindowPaneStore()
  })

  it('keeps the last tab of a pane without a chat from being closed', () => {
    const id = store.getState().bufferActions.openContent(editor('/a.ts'))
    expect(store.getState().bufferActions.getBufferById(id)?.isUncloseable).toBe(true)
  })

  it.each([
    [
      'lets a second tab and the first one close once the pane holds two',
      null,
      { first: false, second: false },
    ],
    ['lets the last tab close again after the other one is removed', 'second', { first: true }],
  ])('%s', (_, removed, expected) => {
    const bufferActions = store.getState().bufferActions
    const ids = {
      first: bufferActions.openContent(editor('/a.ts')),
      second: bufferActions.openContent(editor('/b.ts')),
    }
    if (removed) store.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, ids.second)
    for (const [key, uncloseable] of Object.entries(expected)) {
      expect(bufferActions.getBufferById(ids[key as 'first' | 'second'])?.isUncloseable).toBe(
        uncloseable,
      )
    }
  })
})
