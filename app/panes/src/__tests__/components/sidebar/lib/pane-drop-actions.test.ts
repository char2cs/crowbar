import { beforeEach, describe, expect, it } from 'vitest'
import {
  openChatInOwnPane,
  performRecentsDrop,
  performSidebarPaneDrop,
} from '@/components/sidebar/lib/pane-drop-actions'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { chatPaneIndex } from '@/features/panes/lib/view-selectors'
import { viewChatIds } from '@/features/panes/lib/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'

function row(id: string, over: Partial<SidebarRow> = {}): SidebarRow {
  return {
    id,
    kind: 'chat',
    parentId: null,
    order: 0,
    label: id,
    ownsWorktree: false,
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
    ['a branch that records no owning chat', row('ws-9', { kind: 'branch', workspaceId: 'ws-9' })],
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
