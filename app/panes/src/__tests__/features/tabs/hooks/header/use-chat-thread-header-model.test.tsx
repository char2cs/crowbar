import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/header/use-chat-thread-header-model'

function seedChat(title: string) {
  resetChatStore()
  writeChat({ id: 'chat-1', title, workspaceId: 'w1', parentId: '' } as AgentChat)
}

afterEach(resetEntities)

describe('useChatThreadHeaderModel', () => {
  it('names the chat and the project it lives under', () => {
    seedChat('Fix pricing')
    seedProjects([projectDTO({ id: 'p1', name: 'Rabbyte' })])
    seedHomeTree('p1', { chats: [{ id: 'chat-1', repoId: '', title: 'Fix pricing', order: 0 }] })
    const { result } = renderHook(() => useChatThreadHeaderModel('chat-1'))
    expect(result.current.title).toBe('Fix pricing')
    expect(result.current.route).toEqual({ kind: 'project', name: 'Rabbyte' })
    expect(result.current.lead?.project.id).toBe('p1')
  })

  it('has no place for a chat that lives under no project', () => {
    seedChat('Fix pricing')
    const { result } = renderHook(() => useChatThreadHeaderModel('chat-1'))
    expect(result.current.route).toBeNull()
    expect(result.current.lead).toBeNull()
  })
})
