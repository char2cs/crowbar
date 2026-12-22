import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  openChatInOwnPane,
  performRecentsDrop,
  performSidebarPaneDrop,
} from '@/components/sidebar/drop/pane-drop-actions'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { chatPaneIndex, selectProjectViewIds } from '@/features/panes/lib/view/view-selectors'
import { viewChatIds } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  resetEntities,
  seedHomeTree,
  seedRepos,
  type Repo,
  type Workspace,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const { activeIds, homeIds, activeWsId } = vi.hoisted(() => ({
  activeIds: { current: [] as string[] },
  homeIds: { current: new Map<string, string>() },
  activeWsId: { current: null as string | null },
}))

vi.mock(
  '@/features/workspace/stores/registry/workspace-store-registry',
  async (importOriginal) => ({
    ...(await importOriginal<
      typeof import('@/features/workspace/stores/registry/workspace-store-registry')
    >()),
    getAllActiveWorkspaceIds: () => activeIds.current,
    getActiveWorkspaceId: () => activeWsId.current,
  }),
)

vi.mock('@/features/workspace/lib/home-workspace-resolver', () => ({
  getHomeWorkspaceId: (projectId: string) => homeIds.current.get(projectId) ?? null,
  getHomeOwningChatId: () => null,
}))

vi.mock('@/features/panes/lib/buffer/release-closed-chat', () => ({
  releaseClosedChat: vi.fn(async () => {}),
}))

function row(id: string, over: Partial<SidebarRow> = {}): SidebarRow {
  return {
    id,
    kind: 'chat',
    parentId: null,
    order: 0,
    label: id,
    workspaceId: 'ws-1',
    working: false,
    hasView: false,
    ...over,
  }
}

const actions = () => windowPaneStore.getState().paneActions
const paneOf = (chatId: string) => chatPaneIndex(windowPaneStore.getState().panes).get(chatId)
const viewOf = (chatId: string) => windowPaneStore.getState().panes[paneOf(chatId)!].viewId!
const viewOrder = () => windowPaneStore.getState().viewOrder

function firstChatPerView(): string[] {
  const state = windowPaneStore.getState()
  return state.viewOrder.map((viewId) => viewChatIds(state, viewId)[0])
}

function openChats(...ids: string[]): void {
  for (const id of ids) actions().openChat(id, { projectId: 'p1', workspaceId: 'ws-1' })
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  actions().setActiveProject('p1')
})

describe('openChatInOwnPane', () => {
  it('opens a chat row into a pane of its own', () => {
    openChatInOwnPane(row('chat-a'))

    expect(paneOf('chat-a')).toBeDefined()
  })

  it.each([
    ['a chat with no workspace', row('chat-a', { workspaceId: null })],
    ['a folder', row('folder-1', { kind: 'folder' })],
  ])('opens nothing for %s', (_name, subject) => {
    openChatInOwnPane(subject)

    expect(chatPaneIndex(windowPaneStore.getState().panes).size).toBe(0)
  })
})

describe('performRecentsDrop', () => {
  it('merges a dragged chat into the target chat’s view when dropped onto it', () => {
    openChats('chat-a', 'chat-b')

    performRecentsDrop([row('chat-b')], row('chat-a'), 'into')

    expect(viewChatIds(windowPaneStore.getState(), viewOf('chat-a'))).toContain('chat-b')
    expect(viewOf('chat-b')).toBe(viewOf('chat-a'))
  })

  it('opens the target chat first when it has no pane yet', () => {
    openChats('chat-b')

    performRecentsDrop([row('chat-b')], row('chat-a'), 'into')

    expect(viewOf('chat-b')).toBe(viewOf('chat-a'))
  })

  it.each([
    ['before', ['chat-c', 'chat-a', 'chat-b']],
    ['after', ['chat-a', 'chat-c', 'chat-b']],
  ] as const)('reorders the dragged view %s the target view', (mode, expected) => {
    openChats('chat-a', 'chat-b', 'chat-c')

    performRecentsDrop([row('chat-c')], row('chat-a'), mode)

    expect(firstChatPerView()).toEqual(expected)
  })

  it.each([
    ['a target that is not a chat', [row('chat-b')], row('folder-1', { kind: 'folder' })],
    ['subjects that are not chats', [row('folder-1', { kind: 'folder' })], row('chat-a')],
  ])('does nothing for %s', (_name, subjects, target) => {
    openChats('chat-a', 'chat-b')
    const before = viewOrder()

    performRecentsDrop(subjects, target, 'into')

    expect(viewOrder()).toEqual(before)
    expect(viewOf('chat-a')).not.toBe(viewOf('chat-b'))
  })
})

describe('performSidebarPaneDrop', () => {
  it('splits the target pane to take every dragged chat', () => {
    openChats('chat-a')

    performSidebarPaneDrop([row('chat-b'), row('chat-c')], paneOf('chat-a')!, 'right')

    expect(viewChatIds(windowPaneStore.getState(), viewOf('chat-a')).sort()).toEqual([
      'chat-a',
      'chat-b',
      'chat-c',
    ])
  })
})

const HOME_WS = 'home-ws-p1'
const REPO_CHAT = {
  id: 'chat-repo',
  repoId: 'r1',
  title: 'Repo chat',
  order: 0,
  workspaceId: 'ws-1',
}
const NEW_CHAT = { id: 'chat-new', repoId: 'r1', title: 'feature', order: 1, workspaceId: 'ws-new' }
const MAIN_WORKSPACE: Workspace = { id: 'ws-1', branch: 'main', age: '' }
const NEW_WORKSPACE: Workspace = {
  id: 'ws-new',
  branch: 'feature',
  age: '',
  owningChatId: 'chat-new',
}

function click(chatId: string, workspaceId: string): void {
  openChatInOwnPane(row(chatId, { workspaceId }))
}

function bandChats(): string[] {
  const state = windowPaneStore.getState()
  return selectProjectViewIds(state, 'p1')
    .flatMap((id) => viewChatIds(state, id))
    .sort()
}

function reposWith(workspaces: Workspace[], chats: Repo['chats']): Repo[] {
  return [
    {
      id: 'r1',
      projectId: 'p1',
      name: 'crowbar',
      avatarLabel: 'C',
      avatarColor: 'bg-indigo-700',
      defaultWorkspaceId: 'repo-home-ws',
      workspaces,
      chats,
    },
  ]
}

function seedBand(workspaces: Workspace[], chats: Repo['chats']): void {
  actions().setActiveProject('p1')
  seedRepos(reposWith(workspaces, chats))
}

function seedHomeAndRepoChats(): void {
  homeIds.current.set('p1', HOME_WS)
  activeWsId.current = HOME_WS
  activeIds.current = [HOME_WS, 'ws-1']
  writeChat({ id: 'chat-home', workspaceId: HOME_WS })
  writeChat({ id: 'chat-repo', workspaceId: 'ws-1' })
  seedHomeTree('p1', {
    chats: [{ id: 'chat-home', repoId: '', title: 'Plan', order: 0, workspaceId: HOME_WS }],
    folders: [],
  })
  seedBand([MAIN_WORKSPACE], [REPO_CHAT])
  click('chat-repo', 'ws-1')
  click('chat-home', HOME_WS)
}

function addOwnedWorkspace(): void {
  seedBand([MAIN_WORKSPACE, NEW_WORKSPACE], [REPO_CHAT, NEW_CHAT])
  click('chat-new', 'ws-new')
}

describe('opening an owned workspace chat in the project band', () => {
  beforeEach(() => {
    activeIds.current = []
    homeIds.current = new Map()
    activeWsId.current = null
    resetChatStore()
    resetEntities()
    seedRepos([])
  })

  it('leaves the project-home chat its own Recents entry', () => {
    seedHomeAndRepoChats()
    expect(bandChats()).toEqual(['chat-home', 'chat-repo'])

    activeWsId.current = 'ws-new'
    activeIds.current = [HOME_WS, 'ws-1', 'ws-new']
    writeChat({ id: 'chat-new', workspaceId: 'ws-new' })
    addOwnedWorkspace()

    expect(bandChats()).toEqual(['chat-home', 'chat-new', 'chat-repo'])
    const paneChats = Object.values(windowPaneStore.getState().panes).map((p) => p.chatId)
    expect(paneChats.filter(Boolean).sort()).toEqual(['chat-home', 'chat-new', 'chat-repo'])
  })

  it('keeps the repo chat row when an owned workspace chat opens', () => {
    activeIds.current = ['ws-1']
    seedBand([MAIN_WORKSPACE], [REPO_CHAT])
    click('chat-repo', 'ws-1')
    addOwnedWorkspace()

    expect(bandChats()).toEqual(['chat-new', 'chat-repo'])
    expect(windowPaneStore.getState().viewOrder).toHaveLength(2)
  })
})
