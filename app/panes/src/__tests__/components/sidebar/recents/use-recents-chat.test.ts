import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useRecentsChat } from '@/components/sidebar/recents/use-recents-chat'
import { seedChats, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

describe('useRecentsChat', () => {
  it.each([
    {
      name: 'reads the title, workspace and working flag of the chat',
      chats: [{ id: 'c1', title: 'Hello', workspaceId: 'w2', working: true }],
      chatId: 'c1',
      read: { id: 'c1', title: 'Hello', workspaceId: 'w2', working: true },
    },
    { name: 'is null for a chat the store does not hold', chats: [], chatId: 'gone', read: null },
  ])('$name', ({ chats, chatId, read }) => {
    seedChats(chats)
    const { result } = renderHook(() => useRecentsChat('w1', chatId))
    expect(result.current).toEqual(read)
  })

  it('renders only when what the row draws changes', () => {
    seedChats([{ id: 'c1', title: 'Hello', workspaceId: 'w1' }])
    let renders = 0
    const { result } = renderHook(() => {
      renders += 1
      return useRecentsChat('w1', 'c1')
    })
    const before = renders
    act(() => writeChat({ id: 'c1', liveRunnerId: 'r9' }))
    expect(renders).toBe(before)
    act(() => writeChat({ id: 'c1', title: 'Renamed' }))
    expect(result.current?.title).toBe('Renamed')
  })
})
