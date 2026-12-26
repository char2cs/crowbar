import { describe, it, expect, afterEach, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import {
  getOrCreateWorkspaceStore,
  destroyWorkspaceStore,
  getAllActiveWorkspaceIds,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import {
  useOpenWorkspaceCount,
  useWorkingChatCount,
} from '@/features/workspace/stores/hooks/use-open-workspace-counts'
import { forgetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetChatStore, setChatWorking } from '@/__tests__/__fixtures__/chat/agent-chat'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))
afterEach(() => {
  getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
  resetChatStore()
})

const open = (...ids: string[]) => ids.forEach((id) => getOrCreateWorkspaceStore(id))
const work = (...ids: string[]) => ids.forEach((id) => setChatWorking(id, true))

describe('useOpenWorkspaceCount', () => {
  it('follows the registry as workspaces are opened and destroyed', () => {
    const { result } = renderHook(() => useOpenWorkspaceCount())
    expect(result.current).toBe(0)

    act(() => open('ws-a', 'ws-b'))
    expect(result.current).toBe(2)

    act(() => destroyWorkspaceStore('ws-a'))
    expect(result.current).toBe(1)
  })
})

describe('useWorkingChatCount', () => {
  it('counts the chats the daemon reports mid-turn', () => {
    const { result } = renderHook(() => useWorkingChatCount())
    expect(result.current).toBe(0)

    act(() => work('chat-1', 'chat-2', 'chat-3'))
    expect(result.current).toBe(3)

    act(() => setChatWorking('chat-2', false))
    expect(result.current).toBe(2)
  })

  it.each([
    ['drops a chat the store forgets', () => forgetEntities('chat', ['chat-1'])],
    ['drops a chat that stops working', () => setChatWorking('chat-1', false)],
  ])('%s', (_name, end) => {
    act(() => work('chat-1'))
    const { result } = renderHook(() => useWorkingChatCount())
    expect(result.current).toBe(1)

    act(() => end())
    expect(result.current).toBe(0)
  })
})
