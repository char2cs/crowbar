import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest'
import { killChat, stopChat } from '@/features/agent/api/chat/agent-chat-commands'
import {
  destroyWorkspaceStore,
  getAllActiveWorkspaceIds,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { subscribeWorkspaceEviction } from '@/features/workspace/lib/workspace-eviction-request'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID, BOTTOM_PANE_ID } from '@/features/panes/lib/pane-constants'
import { showingLayout, viewChatIds } from '@/features/panes/lib/view/view-state'
import type { WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { chatPaneIndex, isPaneEmpty } from '@/features/panes/lib/view/view-selectors'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import {
  editorTab,
  makePaneOnlyStore,
  storeHolding,
  threeViewsState,
} from '@/__tests__/__fixtures__/panes/view-state'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  killChat: vi.fn().mockResolvedValue(undefined),
  stopChat: vi.fn().mockResolvedValue(undefined),
}))
function expectEmptyStage(store: ReturnType<typeof makePaneOnlyStore>): void {
  const state = store.getState()
  expect(state.activeViewId).toBeNull()
  const leaves = getAllLeafIds(state.stage)
  expect(leaves).toHaveLength(1)
  expect(isPaneEmpty(state.panes[leaves[0]])).toBe(true)
}

type Store = ReturnType<typeof makePaneOnlyStore>

const actionsOf = (store: Store | WindowPaneStore) => store.getState().paneActions

function open(store: Store, chatId: string, projectId?: string) {
  actionsOf(store).openChat(chatId, { projectId })
  const paneId = chatPaneIndex(store.getState().panes).get(chatId)!
  return { paneId, viewId: store.getState().panes[paneId].viewId! }
}

describe('openChat', () => {
  it('the first chat promotes the showing stage into a row', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('p1')
    const { paneId, viewId } = open(store, 'chat-1')
    const state = store.getState()
    expect(paneId).toBe(ROOT_PANE_ID)
    expect(state.viewOrder).toEqual([viewId])
    expect(state.views[viewId].projectId).toBe('p1')
    expect(state.activeViewId).toBe(viewId)
  })

  it('a second chat is a NEW row that takes the screen; the first keeps its row', () => {
    const store = makePaneOnlyStore()
    const first = open(store, 'chat-1')
    const second = open(store, 'chat-2')
    const state = store.getState()
    expect(state.viewOrder).toEqual([first.viewId, second.viewId])
    expect(state.activeViewId).toBe(second.viewId)
    expect(getAllLeafIds(showingLayout(state))).toEqual([second.paneId])
    expect(state.panes[first.paneId].chatId).toBe('chat-1')
  })

  it('never replaces what a pane shows — even the active one', () => {
    const store = makePaneOnlyStore()
    const first = open(store, 'chat-1')
    actionsOf(store).setActivePane(first.paneId)
    open(store, 'chat-2')
    expect(store.getState().panes[first.paneId].chatId).toBe('chat-1')
  })

  it('an already-open chat is revealed, in place, never opened twice', () => {
    const store = makePaneOnlyStore()
    const first = open(store, 'chat-1')
    open(store, 'chat-2')
    actionsOf(store).openChat('chat-1')
    const state = store.getState()
    expect(state.activeViewId).toBe(first.viewId)
    expect(state.activePaneId).toBe(first.paneId)
    expect(state.viewOrder).toHaveLength(2)
  })

  it('carries the runner it was given', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).openChat('chat-1', { runnerId: 'r1' })
    expect(store.getState().panes[ROOT_PANE_ID].runnerId).toBe('r1')
  })

  it('the stage keeps its editor tabs when a chat lands in it', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).addEditorTabToPane(ROOT_PANE_ID, editorTab('file-1'))
    const { paneId } = open(store, 'chat-1')
    expect(paneId).toBe(ROOT_PANE_ID)
    expect(store.getState().panes[ROOT_PANE_ID].editorTabIds).toEqual(['file-1'])
  })
})

describe('closePane / closeView', () => {
  it('closing a view’s only chat removes its row — no leftover row, no second close', () => {
    const store = makePaneOnlyStore()
    const { paneId } = open(store, 'chat-1')
    actionsOf(store).closePane(paneId)
    expect(store.getState().viewOrder).toEqual([])
    expectEmptyStage(store)
  })

  it('closing the showing view REVEALS the one behind it', () => {
    const store = makePaneOnlyStore()
    const first = open(store, 'chat-1')
    const second = open(store, 'chat-2')
    actionsOf(store).closeView(second.viewId)
    expect(store.getState().activeViewId).toBe(first.viewId)
  })

  it('closeView ends every pane in the view, and never touches a sibling view', () => {
    const store = makePaneOnlyStore()
    const other = open(store, 'chat-0')
    const { viewId } = open(store, 'chat-1')
    store
      .getState()
      .paneActions.dropChatOnPane(
        'chat-2',
        chatPaneIndex(store.getState().panes).get('chat-1')!,
        'right',
      )
    actionsOf(store).closeView(viewId)
    const state = store.getState()
    expect(state.views[viewId]).toBeUndefined()
    expect(chatPaneIndex(state.panes).has('chat-1')).toBe(false)
    expect(chatPaneIndex(state.panes).has('chat-2')).toBe(false)
    expect(state.viewOrder).toEqual([other.viewId])
  })

  it('closing one member of a group leaves the rest showing and grouped', () => {
    const store = makePaneOnlyStore()
    const { paneId, viewId } = open(store, 'chat-1')
    actionsOf(store).dropChatOnPane('chat-2', paneId, 'right')
    actionsOf(store).dropChatOnPane('chat-3', paneId, 'bottom')
    actionsOf(store).closePane(chatPaneIndex(store.getState().panes).get('chat-2')!)
    expect(viewChatIds(store.getState(), viewId)).toEqual(['chat-1', 'chat-3'])
    expect(store.getState().activeViewId).toBe(viewId)
  })

  it('closing a split merges its tabs into the survivor, never its chat', () => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('root-tab'))
    const split = actions.splitPane(ROOT_PANE_ID, 'horizontal')!
    actions.addEditorTabToPane(split, editorTab('split-tab'))
    actions.closePane(split)
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['root-tab', 'split-tab'])
    expect(actions.getPaneById(split)).toBeNull()
  })

  it('does not duplicate a tab the survivor already holds', () => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('shared'))
    const split = actions.splitPane(ROOT_PANE_ID, 'horizontal', 'shared')!
    actions.closePane(split)
    expect(actions.getPaneById(ROOT_PANE_ID)?.editorTabIds).toEqual(['shared'])
  })

  it('closing the sole stage or bottom pane empties it, never deletes it', () => {
    const store = makePaneOnlyStore()
    const actions = store.getState().paneActions
    actions.addEditorTabToPane(ROOT_PANE_ID, editorTab('t'))
    actions.addEditorTabToPane(BOTTOM_PANE_ID, editorTab('b', 'terminal'))
    actions.closePane(ROOT_PANE_ID)
    actions.closePane(BOTTOM_PANE_ID)
    const state = store.getState()
    const stageLeaves = getAllLeafIds(state.stage)
    expect(stageLeaves).toHaveLength(1)
    expect(state.panes[stageLeaves[0]].editorTabIds).toEqual([])
    expect(state.panes[BOTTOM_PANE_ID].editorTabIds).toEqual([])
  })
})

describe('detachPane', () => {
  it('a group member becomes its own row, placed right after the group', () => {
    const store = makePaneOnlyStore()
    const other = open(store, 'chat-0')
    const { paneId, viewId } = open(store, 'chat-1')
    actionsOf(store).reorderView(viewId, other.viewId, 'before')
    actionsOf(store).dropChatOnPane('chat-2', paneId, 'right')
    const member = chatPaneIndex(store.getState().panes).get('chat-2')!

    actionsOf(store).detachPane(member)

    const state = store.getState()
    const detached = state.panes[member].viewId!
    expect(state.viewOrder).toEqual([viewId, detached, other.viewId])
    expect(viewChatIds(state, viewId)).toEqual(['chat-1'])
    expect(viewChatIds(state, detached)).toEqual(['chat-2'])
    expect(state.activeViewId).toBe(detached)
  })

  it('is a no-op for a view’s only chat', () => {
    const store = makePaneOnlyStore()
    const { paneId } = open(store, 'chat-1')
    const before = store.getState().views
    actionsOf(store).detachPane(paneId)
    expect(store.getState().views).toBe(before)
  })
})

describe('reorderView / activateView', () => {
  const three = () => storeHolding(threeViewsState())

  it.each([
    ['moves an id before another', [['v3', 'v1', 'before']], ['v3', 'v1', 'v2']],
    [
      'moves an id after another',
      [
        ['v3', 'v1', 'before'],
        ['v3', 'v2', 'after'],
      ],
      ['v1', 'v2', 'v3'],
    ],
    [
      'never adds or removes a row',
      [
        ['v1', 'missing', 'after'],
        ['v1', 'v1', 'after'],
      ],
      ['v1', 'v2', 'v3'],
    ],
  ] as const)('reordering %s', (_, moves, expected) => {
    const store = three()
    for (const [id, target, placement] of moves) {
      actionsOf(store).reorderView(id, target, placement)
    }
    expect(store.getState().viewOrder).toEqual(expected)
  })

  it('activateView is a pointer write: the showing layout is the record’s', () => {
    const store = three()
    const layout = store.getState().views.v2.layout
    actionsOf(store).activateView('v2')
    expect(store.getState().activeViewId).toBe('v2')
    expect(showingLayout(store.getState())).toBe(layout)
    expect(store.getState().activePaneId).toBe('p-v2')
  })

  it('a switched-to view restores the pane last focused in it', () => {
    const store = three()
    actionsOf(store).dropChatOnPane('c-new', 'p-v2', 'right')
    actionsOf(store).setActivePane('p-v2')
    actionsOf(store).activateView('v1')
    actionsOf(store).activateView('v2')
    expect(store.getState().activePaneId).toBe('p-v2')
  })
})

describe('pinView and unpinView', () => {
  const three = () => storeHolding(threeViewsState())

  it('moves a pinned view to the end of the pinned group, and back to the start of the rest', () => {
    const store = three()
    actionsOf(store).pinView('v3')
    expect(store.getState().viewOrder).toEqual(['v3', 'v1', 'v2'])
    actionsOf(store).pinView('v2')
    expect(store.getState().viewOrder).toEqual(['v3', 'v2', 'v1'])
    actionsOf(store).unpinView('v3')
    expect(store.getState().viewOrder).toEqual(['v2', 'v3', 'v1'])
    expect(store.getState().views.v3.pinned).toBeUndefined()
    expect(store.getState().views.v2.pinned).toBe(true)
  })

  it('reordering never crosses the pinned boundary', () => {
    const store = three()
    actionsOf(store).pinView('v3')
    actionsOf(store).pinView('v2')
    actionsOf(store).reorderView('v1', 'v3', 'before')
    expect(store.getState().viewOrder).toEqual(['v3', 'v2', 'v1'])
    actionsOf(store).reorderView('v2', 'v1', 'after')
    expect(store.getState().viewOrder).toEqual(['v3', 'v2', 'v1'])
    actionsOf(store).reorderView('v3', 'v2', 'after')
    expect(store.getState().viewOrder).toEqual(['v2', 'v3', 'v1'])
  })

  it('a chat detached from a pinned group becomes an unpinned view behind the pinned ones', () => {
    const store = three()
    actionsOf(store).pinView('v1')
    actionsOf(store).dropChatOnPane('c-new', 'p-v1', 'right')
    actionsOf(store).detachPane(chatPaneIndex(store.getState().panes).get('c-new')!)
    const { viewOrder, views } = store.getState()
    expect(viewOrder[0]).toBe('v1')
    expect(views.v1.pinned).toBe(true)
    expect(viewOrder.slice(1).every((id) => !views[id].pinned)).toBe(true)
  })
})

describe('law 1 — a record belongs to one project, fixed at creation', () => {
  it('a new record takes the project the screen is in', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const { viewId } = open(store, 'chat-a')
    expect(store.getState().views[viewId].projectId).toBe('project-a')
  })

  it('a split stays in the record it was carved from', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const { paneId, viewId } = open(store, 'chat-a')
    const split = actionsOf(store).splitPane(paneId, 'horizontal')!
    expect(store.getState().panes[split].viewId).toBe(viewId)
  })

  it("a detached member keeps its group's project, not the active one", () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const { paneId } = open(store, 'chat-a')
    actionsOf(store).dropChatOnPane('chat-b', paneId, 'right')
    actionsOf(store).setActiveProject('project-b')
    actionsOf(store).detachPane(chatPaneIndex(store.getState().panes).get('chat-b')!)
    const detached = store.getState().panes[chatPaneIndex(store.getState().panes).get('chat-b')!]
    expect(store.getState().views[detached.viewId!].projectId).toBe('project-a')
  })

  it("opening another project's chat files it there without taking this screen", () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a = open(store, 'chat-a')
    const b = open(store, 'chat-b', 'project-b')
    expect(store.getState().views[b.viewId].projectId).toBe('project-b')
    expect(store.getState().activeViewId).toBe(a.viewId)
    actionsOf(store).setActiveProject('project-b')
    expect(store.getState().activeViewId).toBe(b.viewId)
  })
})

describe("law 2 — the screen shows one project's view", () => {
  it('switching to a project with nothing open shows the empty stage', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a = open(store, 'chat-a')
    actionsOf(store).setActiveProject('project-b')
    expectEmptyStage(store)
    expect(getAllLeafIds(showingLayout(store.getState()))).not.toContain(a.paneId)
  })

  it("activateView and setActivePane refuse another project's view", () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a = open(store, 'chat-a')
    actionsOf(store).setActiveProject('project-b')
    const b = open(store, 'chat-b')
    actionsOf(store).activateView(a.viewId)
    actionsOf(store).setActivePane(a.paneId)
    expect(store.getState().activeViewId).toBe(b.viewId)
    expect(store.getState().activeViewByProject['project-a']).toBe(a.viewId)
  })

  it("closing this project's last view never reveals another project's", () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    open(store, 'chat-a')
    actionsOf(store).setActiveProject('project-b')
    const b = open(store, 'chat-b')
    actionsOf(store).closeView(b.viewId)
    expect(store.getState().activeViewId).toBeNull()
  })
})

describe('law 3 — off screen is not closed', () => {
  it('switching back is a RETURN to the view you left', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    open(store, 'chat-a1')
    const a2 = open(store, 'chat-a2')
    actionsOf(store).setActiveProject('project-b')
    open(store, 'chat-b')
    actionsOf(store).setActiveProject('project-a')
    expect(store.getState().activeViewId).toBe(a2.viewId)
    expect(store.getState().panes[a2.paneId].chatId).toBe('chat-a2')
  })

  it('a refused cross-project reveal lands ON that pane after the switch', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a = open(store, 'chat-a')
    open(store, 'chat-a2')
    actionsOf(store).setActiveProject('project-b')
    actionsOf(store).openChat('chat-a')
    actionsOf(store).setActiveProject('project-a')
    expect(store.getState().activeViewId).toBe(a.viewId)
    expect(store.getState().activePaneId).toBe(a.paneId)
  })

  it('a project switch changes no rows', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    open(store, 'chat-a')
    actionsOf(store).setActiveProject('project-b')
    open(store, 'chat-b')
    const rows = store.getState().viewOrder
    actionsOf(store).setActiveProject('project-a')
    actionsOf(store).setActiveProject('project-b')
    expect(store.getState().viewOrder).toBe(rows)
  })
})

describe('boot — records minted before the window knew its project', () => {
  it('the FIRST setActiveProject files records with no project', () => {
    const store = makePaneOnlyStore()
    const { viewId } = open(store, 'chat-early')
    expect(store.getState().views[viewId].projectId).toBe('')
    actionsOf(store).setActiveProject('project-a')
    expect(store.getState().views[viewId].projectId).toBe('project-a')
    expect(store.getState().activeViewId).toBe(viewId)
  })

  it('an already-showing view survives the bootstrap over a stale remembered pointer', () => {
    const store = makePaneOnlyStore()
    const old = open(store, 'chat-old')
    store.setState((s) => {
      s.views[old.viewId].projectId = 'project-a'
      s.activeViewByProject['project-a'] = old.viewId
    })
    const fresh = open(store, 'chat-new-thread')
    actionsOf(store).setActiveProject('project-a')
    expect(store.getState().activeViewId).toBe(fresh.viewId)
  })

  it('a LATER switch re-files nothing', () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a = open(store, 'chat-a')
    actionsOf(store).setActiveProject('project-b')
    expect(store.getState().views[a.viewId].projectId).toBe('project-a')
  })
})

describe('closing a project', () => {
  it("closeViewsForProject closes that project's records and their pointer", () => {
    const store = makePaneOnlyStore()
    actionsOf(store).setActiveProject('project-a')
    const a1 = open(store, 'chat-a1')
    const a2 = open(store, 'chat-a2')
    actionsOf(store).setActiveProject('project-b')
    const b = open(store, 'chat-b')

    actionsOf(store).closeViewsForProject('project-a')

    const state = store.getState()
    expect(state.panes[a1.paneId]).toBeUndefined()
    expect(state.panes[a2.paneId]).toBeUndefined()
    expect(state.viewOrder).toEqual([b.viewId])
    expect(viewChatIds(state, b.viewId)).toEqual(['chat-b'])
    expect(state.activeViewByProject['project-a']).toBeUndefined()
  })
})

function openRunnerChat(chatId: string, workspaceId: string) {
  windowPaneStore.getState().paneActions.openChat(chatId, { runnerId: 'runner-1', workspaceId })
}

function expectNoAgentWasEnded() {
  expect(killChat).not.toHaveBeenCalled()
  expect(stopChat).not.toHaveBeenCalled()
}

describe('closing a chat view detaches without ending the agent', () => {
  let evicted: string[]
  let unsubscribe: () => void

  beforeEach(() => {
    vi.clearAllMocks()
    resetWindowPaneStoreForTests()
    evicted = []
    unsubscribe = subscribeWorkspaceEviction((wsId) => evicted.push(wsId))
  })

  afterEach(() => {
    unsubscribe()
    getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
    resetWindowPaneStoreForTests()
    setActiveWorkspaceId('')
  })

  it.each([
    [
      'closePane drops the workspace store outside the keep-alive window and kills nothing',
      'chat',
      null,
      ['ws-1'],
    ],
    ['closing a CHATLESS pane releases nothing', 'chatless', null, []],
    [
      'keeps the workspace the route is currently on, whose view is still mounted',
      'chat',
      'ws-1',
      [],
    ],
  ])('%s', (_, pane, routeWs, expected) => {
    if (routeWs) setActiveWorkspaceId(routeWs)
    if (pane === 'chat') openRunnerChat('chat-1', 'ws-1')
    const { paneActions } = windowPaneStore.getState()
    const closing =
      pane === 'chat' ? ROOT_PANE_ID : paneActions.splitPane(ROOT_PANE_ID, 'horizontal')!

    paneActions.closePane(closing)

    expectNoAgentWasEnded()
    expect(evicted).toEqual(expected)
  })

  it('removing ONE pane from a merged view keeps the workspace its sibling still uses', () => {
    const { paneActions } = windowPaneStore.getState()
    openRunnerChat('chat-1', 'ws-1')
    paneActions.dropChatOnPane('chat-2', ROOT_PANE_ID, 'right', 'ws-1')
    const merged = windowPaneStore
      .getState()
      .paneActions.getAllPaneGroups()
      .find((p) => p.chatId === 'chat-2')!.id

    windowPaneStore.getState().paneActions.closePane(merged)

    expectNoAgentWasEnded()
    expect(evicted).toEqual([])
  })

  it('closeView on a merged view spanning TWO workspaces releases both', () => {
    const { paneActions } = windowPaneStore.getState()
    openRunnerChat('chat-1', 'ws-1')
    paneActions.dropChatOnPane('chat-2', ROOT_PANE_ID, 'right', 'ws-2')
    const view = windowPaneStore.getState().panes[ROOT_PANE_ID].viewId!

    windowPaneStore.getState().paneActions.closeView(view)

    expectNoAgentWasEnded()
    expect([...evicted].sort()).toEqual(['ws-1', 'ws-2'])
  })
})
