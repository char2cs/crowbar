import { describe, it, expect } from 'vitest'
import { restoreWindowPaneState } from '@/features/panes/lib/view/view-repair'
import { viewIntegrityViolations } from '@/features/panes/lib/view/view-integrity'
import { makePane, viewChatIds } from '@/features/panes/lib/view/view-state'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { createLeaf, getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import { buildViewState, row } from '@/__tests__/__fixtures__/panes/view-state'

const band = () =>
  buildViewState({
    views: [
      { id: 'v1', panes: [{ id: 'a', chatId: 'chat-a' }] },
      {
        id: 'v2',
        projectId: 'p2',
        panes: [
          { id: 'b', chatId: 'chat-b' },
          { id: 'c', chatId: 'chat-c' },
        ],
      },
      { id: 'v3', panes: [{ id: 'd', chatId: 'chat-d' }] },
    ],
    active: 'v2',
  })

const repair = (state: ViewState) =>
  restoreWindowPaneState({ ...state, workspaceId: 'window', buffers: [], updatedAt: 0 })

interface Corruption {
  name: string
  corrupt: (state: ViewState) => void
  check: (repaired: ViewState) => void
}

const CORRUPTIONS: Corruption[] = [
  {
    name: 'drops only the chatless record and keeps the rest in order',
    corrupt: (s) => void (s.panes.d = { ...s.panes.d, chatId: null }),
    check: (r) => {
      expect(r.viewOrder).toEqual(['v1', 'v2'])
      expect(r.panes.d).toBeUndefined()
    },
  },
  {
    name: 'drops a leaf naming no pane but keeps its view when a chat survives',
    corrupt: (s) => void (s.views.v2 = { ...s.views.v2, layout: row(['b', 'ghost', 'c']) }),
    check: (r) => expect(viewChatIds(r, 'v2')).toEqual(['chat-b', 'chat-c']),
  },
  {
    name: 'keeps the first pane of a chat held twice (Law 4)',
    corrupt: (s) => void (s.panes.d = { ...s.panes.d, chatId: 'chat-a' }),
    check: (r) => {
      expect(r.viewOrder).toEqual(['v1', 'v2'])
      expect(viewChatIds(r, 'v1')).toEqual(['chat-a'])
    },
  },
  {
    name: 'drops a pane placed in two layouts from the later one',
    corrupt: (s) => void (s.views.v3 = { ...s.views.v3, layout: row(['d', 'a']) }),
    check: (r) => {
      expect(getAllLeafIds(r.views.v3.layout)).toEqual(['d'])
      expect(getAllLeafIds(r.views.v1.layout)).toEqual(['a'])
    },
  },
  {
    name: 'repairs order: duplicates, unknown ids, and records missing from it',
    corrupt: (s) => void (s.viewOrder = ['v2', 'nope', 'v2', 'v1']),
    check: (r) => expect(r.viewOrder).toEqual(['v2', 'v1', 'v3']),
  },
  {
    name: 'clears pointers that name dropped records or panes',
    corrupt: dropGroupChatsAndPoint,
    check: (r) => {
      expect(r.activeViewId).toBeNull()
      expect(r.activeViewByProject).toEqual({})
      expect(r.fullscreenPaneId).toBeNull()
      expect(getAllLeafIds(r.stage)).toContain(r.activePaneId)
    },
  },
  {
    name: 'rebuilds a missing stage or tray and drops a chat left on the stage',
    corrupt: chatOnStageAndMissingTray,
    check: (r) => {
      expect(r.panes.s).toBeUndefined()
      expect(r.viewOrder).toEqual(['v1', 'v2', 'v3'])
    },
  },
  {
    name: 'keeps a pinned flag and gathers the pinned views at the front',
    corrupt: (s) => void (s.views.v3 = { ...s.views.v3, pinned: true }),
    check: (r) => {
      expect(r.viewOrder).toEqual(['v3', 'v1', 'v2'])
      expect(r.views.v3.pinned).toBe(true)
    },
  },
]

function dropGroupChatsAndPoint(s: ViewState) {
  s.panes.b = { ...s.panes.b, chatId: null }
  s.panes.c = { ...s.panes.c, chatId: null }
  s.fullscreenPaneId = 'b'
  s.activeViewByProject = { p2: 'v2', p1: 'v2' }
}

function chatOnStageAndMissingTray(s: ViewState) {
  s.panes.s = makePane('s', null, { chatId: 'chat-s' })
  s.stage = createLeaf('s')
  s.bottomLayout = createLeaf('gone')
}

describe('restoreWindowPaneState', () => {
  it('returns a valid state unchanged in substance', () => {
    const state = band()
    const repaired = repair(state)
    expect(viewIntegrityViolations(repaired)).toEqual([])
    expect(repaired.viewOrder).toEqual(['v1', 'v2', 'v3'])
    expect(repaired.views).toEqual(state.views)
    expect(repaired.panes).toEqual(state.panes)
    expect(repaired.activeViewId).toBe('v2')
    expect(repaired.activePaneId).toBe(state.activePaneId)
  })

  it.each(CORRUPTIONS)('$name', ({ corrupt, check }) => {
    const state = band()
    corrupt(state)
    const repaired = repair(state)
    expect(viewIntegrityViolations(repaired)).toEqual([])
    check(repaired)
  })

  it('does not mutate its input', () => {
    const state = band()
    state.panes.d = { ...state.panes.d, chatId: null }
    const snapshot = JSON.stringify(state)
    repair(state)
    expect(JSON.stringify(state)).toBe(snapshot)
  })

  it('an unpinned layout saved before pinning existed loads with nothing pinned', () => {
    const repaired = repair(band())
    expect(Object.values(repaired.views).some((v) => v.pinned)).toBe(false)
  })
})
