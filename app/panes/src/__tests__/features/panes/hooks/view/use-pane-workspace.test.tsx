import type { ReactNode } from 'react'
import { afterEach, describe, expect, it } from 'vitest'
import { act, cleanup, renderHook } from '@testing-library/react'
import { usePaneWorkspace } from '@/features/panes/hooks/view/use-pane-workspace'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import {
  destroyWorkspaceStore,
  getAllActiveWorkspaceIds,
  getOrCreateWorkspaceStore,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

function setup() {
  const a = getOrCreateWorkspaceStore('ws-a')
  const b = getOrCreateWorkspaceStore('ws-b')
  setActiveWorkspaceId('ws-a')
  const wrapper = ({ children }: { children: ReactNode }) => (
    <WorkspaceStoreContext.Provider value={a}>{children}</WorkspaceStoreContext.Provider>
  )
  return { a, b, wrapper }
}

afterEach(() => {
  cleanup()
  resetChatStore()
  setActiveWorkspaceId(null)
  getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
})

describe('usePaneWorkspace', () => {
  it('gives a chat pane its own workspace and never re-renders when the active workspace flips', () => {
    const { b, wrapper } = setup()
    let renders = 0
    const { result } = renderHook(
      () => {
        renders += 1
        return usePaneWorkspace({ chatId: 'chat-1', workspaceId: 'ws-b' })
      },
      { wrapper },
    )
    expect(result.current.wsId).toBe('ws-b')
    expect(result.current.chatStore).toBe(b)
    const before = renders

    act(() => setActiveWorkspaceId('ws-b'))
    act(() => setActiveWorkspaceId('ws-a'))

    expect(renders).toBe(before)
  })

  it.each([
    [
      'follows its chat to the workspace a move took it to',
      { chatId: 'chat-1', workspaceId: 'ws-a' },
      () => writeChat({ id: 'chat-1', workspaceId: 'ws-b' }),
      'ws-a',
    ],
    [
      'makes a chatless pane follow the active workspace',
      { chatId: null, workspaceId: null },
      () => setActiveWorkspaceId('ws-b'),
      'ws-a',
    ],
  ])('%s', (_, pane, move, initial) => {
    const { a, b, wrapper } = setup()
    writeChat({ id: 'chat-1', workspaceId: 'ws-a' })
    const { result } = renderHook(() => usePaneWorkspace(pane), { wrapper })
    expect(result.current.wsId).toBe(initial)
    expect(result.current.chatStore).toBe(a)

    act(move)

    expect(result.current.wsId).toBe('ws-b')
    expect(result.current.chatStore).toBe(b)
  })
})
