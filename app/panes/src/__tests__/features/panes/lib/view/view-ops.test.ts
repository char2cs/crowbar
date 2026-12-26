import { describe, it, expect, vi, afterEach } from 'vitest'
import { makePane, showingLayout, viewChatIds } from '@/features/panes/lib/view/view-state'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { restoreWindowPaneState } from '@/features/panes/lib/view/view-repair'
import {
  destroyWorkspaceStore,
  getOrCreateWorkspaceStore,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'
import {
  assertViewIntegrity,
  buildViewState,
  editorTab,
  makePaneOnlyStore,
} from '@/__tests__/__fixtures__/panes/view-state'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'
import {
  commitViewWrite,
  fillPane,
  insertPane,
  movePane,
  removePane,
  removeView,
} from '@/features/panes/lib/view/view-ops'
import { viewIntegrityViolations } from '@/features/panes/lib/view/view-integrity'

const twoViews = () =>
  buildViewState({
    views: [
      { id: 'v1', panes: [{ id: 'a', chatId: 'chat-a' }] },
      {
        id: 'v2',
        panes: [
          { id: 'b', chatId: 'chat-b' },
          { id: 'c', chatId: 'chat-c' },
        ],
      },
    ],
    active: 'v1',
    activeProjectId: 'p1',
  })

const chatlessSibling = (tab: string, activeProjectId?: string) =>
  buildViewState({
    views: [
      {
        id: 'v1',
        panes: [
          { id: 'a', chatId: 'chat-a' },
          { id: 'e', editorTabIds: [tab] },
        ],
      },
    ],
    activeProjectId,
  })

const twoTabbedChats = () =>
  buildViewState({
    views: [
      {
        id: 'v1',
        panes: [
          { id: 'a', chatId: 'chat-a', editorTabIds: ['t1'] },
          { id: 'b', chatId: 'chat-b', editorTabIds: ['t2'] },
        ],
      },
    ],
  })

describe('insertPane', () => {
  it('a new record is appended to viewOrder with the pane as its only leaf', () => {
    const state = twoViews()
    const viewId = insertPane(state, makePane('d', null, { chatId: 'chat-d' }), {
      kind: 'view',
      projectId: 'p1',
    })
    expect(viewId).toBeTruthy()
    expect(state.viewOrder).toEqual(['v1', 'v2', viewId])
    expect(state.views[viewId!].layout).toEqual({ type: 'pane', id: 'd' })
    expect(state.panes.d.viewId).toBe(viewId)
    assertViewIntegrity(state)
  })

  it('places a record directly after `after`', () => {
    const state = twoViews()
    const viewId = insertPane(state, makePane('d', null, { chatId: 'chat-d' }), {
      kind: 'view',
      projectId: 'p1',
      after: 'v1',
    })
    expect(state.viewOrder).toEqual(['v1', viewId, 'v2'])
  })

  it('refuses a chatless pane as a record of its own (invariant 2)', () => {
    const state = twoViews()
    expect(
      insertPane(state, makePane('d', null), { kind: 'view', projectId: 'p1' }),
    ).toBeUndefined()
    expect(state.panes.d).toBeUndefined()
  })

  it('a split joins the target view', () => {
    const state = twoViews()
    const joined = insertPane(state, makePane('d', null, { chatId: 'chat-d' }), {
      kind: 'split',
      targetPaneId: 'a',
      direction: 'horizontal',
      placement: 'after',
    })
    expect(joined).toBe('v1')
    expect(viewChatIds(state, 'v1')).toEqual(['chat-a', 'chat-d'])
    assertViewIntegrity(state)
  })

  it('a chat split into the stage promotes the stage into a record', () => {
    const state = buildViewState({ views: [], active: null, activeProjectId: 'p1' })
    const joined = insertPane(state, makePane('d', null, { chatId: 'chat-d' }), {
      kind: 'split',
      targetPaneId: 'root-pane',
      direction: 'horizontal',
      placement: 'after',
    })
    expect(joined).toBeTruthy()
    expect(state.views[joined!].projectId).toBe('p1')
    expect(getAllLeafIds(state.views[joined!].layout)).toEqual(['root-pane', 'd'])
    expect(state.activeViewId).toBe(joined)
    expect(getAllLeafIds(state.stage)).toHaveLength(1)
    expect(state.panes[getAllLeafIds(state.stage)[0]].chatId).toBeNull()
    assertViewIntegrity(state)
  })

  it('never puts a chat in the bottom tray', () => {
    const state = twoViews()
    const joined = insertPane(state, makePane('d', null, { chatId: 'chat-d' }), {
      kind: 'split',
      targetPaneId: 'bottom-pane',
      direction: 'vertical',
      placement: 'after',
    })
    expect(joined).toBeUndefined()
    expect(state.panes.d).toBeUndefined()
  })
})

describe('removePane', () => {
  it('the last chat leaving a view removes the record in the same step', () => {
    const state = twoViews()
    removePane(state, 'a')
    expect(state.views.v1).toBeUndefined()
    expect(state.viewOrder).toEqual(['v2'])
    expect(state.activeViewId).toBe('v2')
    assertViewIntegrity(state)
  })

  it('the view that comes forward shows the same workspace, else the stage', () => {
    const state = buildViewState({
      views: [
        { id: 'v1', panes: [{ id: 'a', chatId: 'chat-a', workspaceId: 'ws-a' }] },
        { id: 'v2', panes: [{ id: 'b', chatId: 'chat-b', workspaceId: 'ws-b' }] },
        { id: 'v3', panes: [{ id: 'c', chatId: 'chat-c', workspaceId: 'ws-a' }] },
      ],
      active: 'v1',
      activeProjectId: 'p1',
    })
    state.mostRecentActivePaneIds = ['a', 'b', 'c']
    removePane(state, 'a')
    expect(state.activeViewId).toBe('v3')
    removePane(state, 'c')
    expect(state.activeViewId).toBeNull()
    expect(state.views.v2).toBeDefined()
    assertViewIntegrity(state)
  })

  it('a view keeps its record while another chat remains', () => {
    const state = twoViews()
    removePane(state, 'b')
    expect(viewChatIds(state, 'v2')).toEqual(['chat-c'])
    assertViewIntegrity(state)
  })

  it('a view left with only chatless panes is removed with them', () => {
    const state = chatlessSibling('tab-1', 'p1')
    removePane(state, 'a')
    expect(state.views.v1).toBeUndefined()
    expect(state.panes.e).toBeUndefined()
    expect(state.activeViewId).toBeNull()
    assertViewIntegrity(state)
  })

  it('hands the leaving pane’s tabs to the survivor', () => {
    const state = twoTabbedChats()
    removePane(state, 'b')
    expect(state.panes.a.editorTabIds).toEqual(['t1', 't2'])
  })

  it('emptying the stage reseeds it with one empty pane', () => {
    const state = buildViewState({ views: [], active: null })
    removePane(state, 'root-pane')
    const leaves = getAllLeafIds(state.stage)
    expect(leaves).toHaveLength(1)
    expect(state.panes[leaves[0]].editorTabIds).toEqual([])
    assertViewIntegrity(state)
  })

  it('emptying the bottom tray reseeds it', () => {
    const state = twoViews()
    removePane(state, 'bottom-pane')
    expect(getAllLeafIds(state.bottomLayout)).toEqual(['bottom-pane'])
    assertViewIntegrity(state)
  })
})

describe('movePane', () => {
  it('a merge that takes the source view’s last chat removes that view', () => {
    const state = twoViews()
    const moved = movePane(state, 'a', {
      kind: 'split',
      targetPaneId: 'b',
      direction: 'horizontal',
      placement: 'before',
    })
    expect(moved).toBe(true)
    expect(state.views.v1).toBeUndefined()
    expect(viewChatIds(state, 'v2')).toEqual(['chat-a', 'chat-b', 'chat-c'])
    expect(state.panes.a.viewId).toBe('v2')
    assertViewIntegrity(state)
  })

  it('a merge leaves a multi-chat source view standing', () => {
    const state = twoViews()
    movePane(state, 'c', {
      kind: 'split',
      targetPaneId: 'a',
      direction: 'horizontal',
      placement: 'after',
    })
    expect(viewChatIds(state, 'v1')).toEqual(['chat-a', 'chat-c'])
    expect(viewChatIds(state, 'v2')).toEqual(['chat-b'])
    assertViewIntegrity(state)
  })

  it('moving within one view re-tiles it', () => {
    const state = twoViews()
    movePane(state, 'c', {
      kind: 'split',
      targetPaneId: 'b',
      direction: 'vertical',
      placement: 'before',
    })
    expect(viewChatIds(state, 'v2')).toEqual(['chat-c', 'chat-b'])
    assertViewIntegrity(state)
  })

  it('a move into a new record lands after `after`, same project', () => {
    const state = twoViews()
    expect(movePane(state, 'c', { kind: 'view', projectId: 'p1', after: 'v1' })).toBe(true)
    const newId = state.panes.c.viewId!
    expect(state.viewOrder).toEqual(['v1', newId, 'v2'])
    expect(viewChatIds(state, 'v2')).toEqual(['chat-b'])
    assertViewIntegrity(state)
  })

  it('a chat moved onto the stage promotes it', () => {
    const state = buildViewState({
      views: [{ id: 'v1', panes: [{ id: 'a', chatId: 'chat-a' }] }],
      active: null,
      activeProjectId: 'p1',
    })
    movePane(state, 'a', {
      kind: 'split',
      targetPaneId: 'root-pane',
      direction: 'horizontal',
      placement: 'after',
    })
    expect(state.views.v1).toBeUndefined()
    const viewId = state.panes.a.viewId!
    expect(getAllLeafIds(state.views[viewId].layout)).toEqual(['root-pane', 'a'])
    assertViewIntegrity(state)
  })
})

describe('fillPane', () => {
  it('filling the stage promotes it — its layout becomes the record’s', () => {
    const state = buildViewState({ views: [], active: null, activeProjectId: 'p1' })
    const viewId = fillPane(state, 'root-pane', {
      chatId: 'chat-a',
      runnerId: null,
      projectId: 'p1',
    })
    expect(viewId).toBe('root-pane')
    expect(state.views['root-pane'].layout).toEqual({ type: 'pane', id: 'root-pane' })
    expect(state.activeViewId).toBe('root-pane')
    expect(state.stage).not.toEqual({ type: 'pane', id: 'root-pane' })
    assertViewIntegrity(state)
  })

  it('filling a chatless pane in a view joins that view', () => {
    const state = chatlessSibling('t')
    expect(fillPane(state, 'e', { chatId: 'chat-e', runnerId: null, projectId: 'p1' })).toBe('v1')
    expect(viewChatIds(state, 'v1')).toEqual(['chat-a', 'chat-e'])
  })

  it('never replaces a chat (invariant 5)', () => {
    const state = twoViews()
    expect(
      fillPane(state, 'a', { chatId: 'chat-z', runnerId: null, projectId: 'p1' }),
    ).toBeUndefined()
    expect(state.panes.a.chatId).toBe('chat-a')
  })
})

describe('removeView', () => {
  it('drops the record, its panes and any pointer to it', () => {
    const state = twoViews()
    removeView(state, 'v1')
    expect(state.views.v1).toBeUndefined()
    expect(state.panes.a).toBeUndefined()
    expect(state.activeViewByProject.p1).toBe('v2')
    assertViewIntegrity(state)
  })

  it('the last view of the project leaves the stage showing', () => {
    const state = buildViewState({ views: [{ id: 'v1', panes: [{ id: 'a', chatId: 'x' }] }] })
    removeView(state, 'v1')
    expect(state.activeViewId).toBeNull()
    expect(getAllLeafIds(showingLayout(state))).toContain(state.activePaneId)
    assertViewIntegrity(state)
  })
})

describe('viewIntegrityViolations', () => {
  it('flags a record with no chat, a chat in two panes and a stage chat', () => {
    const state = twoViews()
    state.panes.a.chatId = null
    state.panes.b.chatId = 'chat-c'
    state.panes['root-pane'].chatId = 'chat-s'
    const text = viewIntegrityViolations(state).join('\n')
    expect(text).toMatch(/view v1 holds no chat/)
    expect(text).toMatch(/chat chat-c is in panes/)
    expect(text).toMatch(/stage pane root-pane holds chat/)
  })

  it('flags viewOrder drift and a pane in no layout', () => {
    const state = twoViews()
    state.viewOrder = ['v1']
    state.panes.orphan = makePane('orphan', null)
    const text = viewIntegrityViolations(state).join('\n')
    expect(text).toMatch(/view v2 missing from viewOrder/)
    expect(text).toMatch(/pane orphan is in no layout/)
  })
})

describe('commitViewWrite — focus is derived from pane writes', () => {
  it('focus never names a removed pane, whichever op removed it', () => {
    for (const op of [
      (s: ReturnType<typeof twoViews>) => removePane(s, 'b'),
      (s: ReturnType<typeof twoViews>) => removeView(s, 'v2'),
      (s: ReturnType<typeof twoViews>) =>
        movePane(s, 'b', { kind: 'view', projectId: 'p1', after: 'v2' }),
    ]) {
      const state = twoViews()
      state.activeViewId = 'v2'
      state.activePaneId = 'b'
      commitViewWrite(state, op)
      expect(state.panes[state.activePaneId]).toBeDefined()
      assertViewIntegrity(state)
    }
  })
})

vi.mock('@/features/panes/lib/buffer/release-closed-chat', () => ({
  releaseClosedChat: vi.fn(async () => {}),
}))

afterEach(() => destroyWorkspaceStore('ws-seq'))

function prng(seed: number): () => number {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

type Store = ReturnType<typeof makePaneOnlyStore>
type Step = { name: string; row: boolean; run: () => void }

const CHATS = Array.from({ length: 8 }, (_, i) => `chat-${i}`)
const PROJECTS = ['p1', 'p2']
const ZONES = ['center', 'left', 'right', 'top', 'bottom'] as const

function rowSet(state: ViewState): string {
  return [...state.viewOrder].sort().join(',')
}

function snapshot(s: ViewState): WorkspaceLayout {
  return structuredClone({
    workspaceId: 'window',
    panes: s.panes,
    views: s.views,
    viewOrder: s.viewOrder,
    activeViewId: s.activeViewId,
    activeViewByProject: s.activeViewByProject,
    stage: s.stage,
    bottomLayout: s.bottomLayout,
    activePaneId: s.activePaneId,
    mostRecentActivePaneIds: s.mostRecentActivePaneIds,
    buffers: [],
    sidebarWidth: 0,
    rightSidebarWidth: 0,
    updatedAt: 0,
  }) as WorkspaceLayout
}

function corruptRoundTrip(store: Store, rand: () => number): void {
  const s = store.getState()
  const layout = snapshot(s)
  const victim = s.viewOrder[Math.floor(rand() * s.viewOrder.length)]
  const kind = Math.floor(rand() * 5)
  if (victim) {
    const leaves = getAllLeafIds(layout.views![victim].layout)
    if (kind === 0) for (const id of leaves) layout.panes[id].chatId = null
    if (kind === 1) delete layout.panes[leaves[0]]
    if (kind === 2) layout.panes[leaves[0]].viewId = 'elsewhere'
  }
  if (kind === 3) layout.viewOrder = [...(layout.viewOrder ?? []), 'bogus', 'bogus']
  if (kind === 4) layout.activeViewId = 'bogus'
  const state = restoreWindowPaneState(layout)
  assertViewIntegrity(state)
  const survives = (id: string) =>
    id !== victim || kind > 2 || (kind > 0 && viewChatIds(state, id).length > 0)
  const expected = s.viewOrder.filter(survives)
  expect(state.viewOrder).toEqual(expected)
  store.setState({ ...state, activeProjectId: s.activeProjectId })
}

function roundTrip(store: Store): void {
  const s = store.getState()
  const state = restoreWindowPaneState(snapshot(s))
  store.setState({ ...state, activeProjectId: s.activeProjectId })
}

interface StepContext {
  a: PaneActions
  chat: string
  pane: string
  project: string
  chatPane: string | undefined
  view: string | undefined
  rand: () => number
  pick: <T>(xs: readonly T[]) => T | undefined
}

function rowSteps({ a, chat, pane, project, chatPane, view }: StepContext): Step[] {
  return [
    {
      name: `openChat ${chat} ${project}`,
      row: true,
      run: () => a.openChat(chat, { projectId: project }),
    },
    { name: `openChat ${chat}`, row: true, run: () => a.openChat(chat) },
    { name: `closePane ${pane}`, row: true, run: () => a.closePane(pane) },
    { name: `closeView ${view}`, row: true, run: () => view && a.closeView(view) },
    { name: `forgetChat ${chat}`, row: true, run: () => a.forgetChat(chat) },
    { name: `detachPane ${chatPane}`, row: true, run: () => chatPane && a.detachPane(chatPane) },
    {
      name: `retargetPane ${chatPane} ${chat}`,
      row: true,
      run: () => chatPane && a.retargetPane(chatPane, chat, 'runner'),
    },
    {
      name: `adoptBackgroundChat ${chat}`,
      row: true,
      run: () => a.adoptBackgroundChat(chat, project),
    },
  ]
}

function dropStep({ a, chat, pane, pick }: StepContext): Step {
  return {
    name: `dropChatOnPane ${chat} ${pane}`,
    row: true,
    run: () => a.dropChatOnPane(chat, pane, pick(ZONES)!),
  }
}

function reorderStep({ a, view, pick, rand }: StepContext, order: string[]): Step {
  return {
    name: `reorderView ${view}`,
    row: false,
    run: () => view && a.reorderView(view, pick(order)!, rand() < 0.5 ? 'before' : 'after'),
  }
}

function quietSteps({ a, pane, project, view, pick }: StepContext, store: Store): Step[] {
  const tabs = store.getState().panes[pane].editorTabIds
  return [
    { name: `setPaneRunner ${pane}`, row: false, run: () => a.setPaneRunner(pane, 'r2') },
    { name: `setActiveProject ${project}`, row: false, run: () => a.setActiveProject(project) },
    { name: `setActivePane ${pane}`, row: false, run: () => a.setActivePane(pane) },
    { name: `activateView ${view}`, row: false, run: () => view && a.activateView(view) },
    { name: `splitPane ${pane}`, row: false, run: () => a.splitPane(pane, 'horizontal', 'tab-s') },
    {
      name: `addEditorTab ${pane}`,
      row: false,
      run: () => a.addEditorTabToPane(pane, editorTab('tab-x')),
    },
    {
      name: `removeEditorTab ${pane}`,
      row: false,
      run: () => a.removeEditorTabFromPane(pane, pick(tabs) ?? 'none'),
    },
  ]
}

function lifecycleSteps(store: Store, rand: () => number): Step[] {
  return [
    { name: 'workspace unmount', row: false, run: remountWorkspace },
    { name: 'reconnect seed', row: false, run: () => {} },
    { name: 'hydrate round-trip', row: false, run: () => roundTrip(store) },
    { name: 'corrupt hydrate', row: true, run: () => corruptRoundTrip(store, rand) },
  ]
}

function remountWorkspace() {
  getOrCreateWorkspaceStore('ws-seq')
  destroyWorkspaceStore('ws-seq')
}

function steps(store: Store, rand: () => number): Step[] {
  const pick = <T>(xs: readonly T[]): T | undefined => xs[Math.floor(rand() * xs.length)]
  const s = store.getState()
  const paneIds = Object.keys(s.panes)
  const ctx: StepContext = {
    a: s.paneActions,
    chat: pick(CHATS)!,
    pane: pick(paneIds)!,
    project: pick(PROJECTS)!,
    chatPane: pick(paneIds.filter((id) => s.panes[id].chatId)),
    view: pick(s.viewOrder),
    rand,
    pick,
  }
  return [
    ...rowSteps(ctx),
    dropStep(ctx),
    reorderStep(ctx, s.viewOrder),
    ...quietSteps(ctx, store),
    ...lifecycleSteps(store, rand),
  ]
}

function assertStepInvariants(label: string, step: Step, before: ViewState, after: ViewState) {
  assertViewIntegrity(after)
  expect(after.panes[after.activePaneId], label).toBeDefined()
  if (!step.row) expect(rowSet(after), label).toBe(rowSet(before))
  if (!step.name.startsWith('retargetPane')) assertChatsKept(label, before, after)
  for (const viewId of after.viewOrder) {
    expect(viewChatIds(after, viewId).length, label).toBeGreaterThan(0)
  }
}

function assertChatsKept(label: string, before: ViewState, after: ViewState) {
  for (const [id, pane] of Object.entries(after.panes)) {
    const prior = before.panes[id]?.chatId
    if (prior && pane.chatId) expect(pane.chatId, label).toBe(prior)
  }
}

function runStep(step: Step, label: string) {
  try {
    step.run()
  } catch (err) {
    throw new Error(`${label} threw: ${(err as Error).message}`, { cause: err })
  }
}

function runSequence(seed: number, length: number): void {
  const rand = prng(seed)
  const store = makePaneOnlyStore()
  for (let i = 0; i < length; i++) {
    const options = steps(store, rand)
    const step = options[Math.floor(rand() * options.length)]
    const before = store.getState()
    const label = `seed ${seed} step ${i}: ${step.name}`
    runStep(step, label)
    assertStepInvariants(label, step, before, store.getState())
  }
}

describe('view actions — seeded sequences', () => {
  it.each([1, 2, 3, 5, 8, 13, 21, 34, 55, 89, 144, 233])(
    'seed %i: invariants hold and only row actions move rows',
    (seed) => runSequence(seed, 400),
  )
})
