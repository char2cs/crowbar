import { afterEach, describe, expect, it } from 'vitest'
import { paneChatWorkspaceId } from '@/features/panes/lib/chat/pane-chat-workspace-id'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

afterEach(() => resetChatStore())

describe('paneChatWorkspaceId', () => {
  it.each([
    ['no pane', undefined, null],
    ['a pane without a chat', { chatId: null, workspaceId: 'ws-a' }, null],
    ['a chat the entity store does not know', { chatId: 'c1', workspaceId: 'ws-a' }, 'ws-a'],
    ['a chat with no recorded workspace at all', { chatId: 'c1', workspaceId: null }, null],
  ])('answers for %s', (_, pane, expected) => {
    expect(paneChatWorkspaceId(pane)).toBe(expected)
  })

  it('prefers the workspace the chat entity moved to over the pane record', () => {
    writeChat({ id: 'c1', workspaceId: 'ws-b' })
    expect(paneChatWorkspaceId({ chatId: 'c1', workspaceId: 'ws-a' })).toBe('ws-b')
  })
})
