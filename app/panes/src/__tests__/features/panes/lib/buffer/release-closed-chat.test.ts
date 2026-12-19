import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  killChat: vi.fn().mockResolvedValue(undefined),
  stopChat: vi.fn().mockResolvedValue(undefined),
}))
vi.mock('@/features/workspace/stores/registry/workspace-store-registry', () => ({
  getActiveWorkspaceId: vi.fn(() => null),
}))

<<<<<<< HEAD:app/panes/src/__tests__/features/panes/lib/buffer/release-closed-chat.test.ts
import { releaseClosedChat } from '@/features/panes/lib/buffer/release-closed-chat'
import { killChat, stopChat } from '@/features/agent/api/chat/agent-chat-commands'
import { getActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
=======
import { releaseClosedChat } from '@/features/panes/lib/buffer/release-closed-chat'
import { killChat, stopChat } from '@/features/agent/api/chat/agent-chat-commands'
import { getActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/panes/lib/release-closed-chat.test.ts
import { subscribeWorkspaceEviction } from '@/features/workspace/lib/workspace-eviction-request'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'

const activeWs = vi.mocked(getActiveWorkspaceId)

function pane(id: string, chatId: string | null, workspaceId: string | null = null): PaneGroup {
  return {
    id,
    type: 'group',
    chatId,
    runnerId: null,
    workspaceId,
    editorTabIds: [],
    activeEditorTabId: null,
    editorOpen: false,
    viewId: id,
  }
}

const panesOf = (panes: PaneGroup[]) => () => Object.fromEntries(panes.map((p) => [p.id, p]))

let evicted: string[]
let unsubscribe: () => void

beforeEach(() => {
  vi.clearAllMocks()
  activeWs.mockReturnValue(null)
  evicted = []
  unsubscribe = subscribeWorkspaceEviction((wsId) => evicted.push(wsId))
})

afterEach(() => {
  unsubscribe()
  resetChatStore()
})

describe('releaseClosedChat', () => {
  it('never ends the chat’s agent', () => {
    releaseClosedChat('chat-1', 'ws-1', panesOf([]))

    expect(killChat).not.toHaveBeenCalled()
    expect(stopChat).not.toHaveBeenCalled()
  })

  it.each([
    [
      'asks for the workspace to be evicted once nothing of it is on screen',
      'ws-1',
      [],
      null,
      ['ws-1'],
    ],
    [
      'keeps everything while the chat is still up in another pane',
      'ws-1',
      [pane('p2', 'chat-1', 'ws-1')],
      null,
      [],
    ],
    ['does nothing for a member with no recorded workspace', null, [], null, []],
    [
      'keeps the workspace while another of ITS OWN chats still has a view',
      'ws-1',
      [pane('p2', 'chat-2', 'ws-1')],
      null,
      [],
    ],
    [
      "leaves another workspace's still-open chat out of it",
      'ws-1',
      [pane('p2', 'chat-2', 'ws-2')],
      null,
      ['ws-1'],
    ],
    ['never evicts the workspace the route is currently on', 'ws-1', [], 'ws-1', []],
  ])('%s', (_, closedWs, remaining, routeWs, expected) => {
    activeWs.mockReturnValue(routeWs)

    releaseClosedChat('chat-1', closedWs, panesOf(remaining))

    expect(evicted).toEqual(expected)
  })

  it('evicts the workspace a still-open chat moved out of', () => {
    writeChat({ id: 'chat-2', workspaceId: 'ws-2' })
    releaseClosedChat('chat-1', 'ws-1', panesOf([pane('p2', 'chat-2', 'ws-1')]))

    expect(evicted).toEqual(['ws-1'])
  })
})
