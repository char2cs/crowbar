import { describe, expect, it } from 'vitest'
import { viewIntegrityViolations } from '@/features/panes/lib/view/view-integrity'
import { makePane } from '@/features/panes/lib/view/view-state'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { twoViewsState } from '@/__tests__/__fixtures__/panes/view-state'

const BREAKS: { name: string; break: (state: ViewState) => void }[] = [
  { name: 'a view order naming no view', break: (s) => void (s.viewOrder = ['v1', 'v2', 'nope']) },
  { name: 'a view missing from the order', break: (s) => void (s.viewOrder = ['v1']) },
  { name: 'a duplicate in the order', break: (s) => void (s.viewOrder = ['v1', 'v2', 'v2']) },
  { name: 'an active view naming no view', break: (s) => void (s.activeViewId = 'nope') },
  { name: 'an active pane that is not on screen', break: (s) => void (s.activePaneId = 'b') },
  { name: 'a stale per-project pointer', break: (s) => void (s.activeViewByProject = { p1: 'x' }) },
  { name: 'a fullscreen pane naming no pane', break: (s) => void (s.fullscreenPaneId = 'nope') },
  { name: 'a chat held by two panes', break: (s) => void (s.panes.c.chatId = 'chat-a') },
  { name: 'a pane naming the wrong view', break: (s) => void (s.panes.b.viewId = 'v1') },
  {
    name: 'a chat left on the stage',
    break: (s) => void (s.panes.s = makePane('s', null, { chatId: 'chat-s' })),
  },
]

describe('viewIntegrityViolations', () => {
  it('reports nothing for a consistent band', () => {
    expect(viewIntegrityViolations(twoViewsState())).toEqual([])
  })

  it.each(BREAKS)('reports $name', ({ break: corrupt }) => {
    const state = twoViewsState()
    corrupt(state)
    expect(viewIntegrityViolations(state).length).toBeGreaterThan(0)
  })
})
