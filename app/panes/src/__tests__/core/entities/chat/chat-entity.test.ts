import { describe, expect, it } from 'vitest'
import { chatEntityOf } from '@/core/entities/chat/chat-entity'
import type { ChatFrameData } from '@/core/entities/chat/chat-frame-data'
import { chatEntity } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const frame = (over: Partial<ChatFrameData>): ChatFrameData => ({
  ...chatEntity({ id: 'c1' }),
  ...over,
})

describe('chatEntityOf', () => {
  it.each([
    {
      title: 'keeps the scope the frame carries',
      data: frame({ workspaceId: 'ws-1', projectId: 'p1', repoId: 'r1' }),
      expected: { workspaceId: 'ws-1', projectId: 'p1', repoId: 'r1' },
    },
    {
      title: 'falls back to the chat id, the space id and an empty repo',
      data: { ...frame({}), workspaceId: undefined, projectId: undefined, spaceId: 'sp1' },
      expected: { workspaceId: 'c1', projectId: 'sp1', repoId: '' },
    },
  ])('$title', ({ data, expected }) => {
    expect(chatEntityOf(data)).toMatchObject(expected)
  })
})
