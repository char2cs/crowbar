import { afterEach, describe, expect, it } from 'vitest'
import { renderHook } from '@testing-library/react'
import { useChatTitle } from '@/features/agent/hooks/chat/use-chat-title'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import {
  chatEntity,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const titleOf = (chatId: string) => renderHook(() => useChatTitle(chatId)).result.current

describe('useChatTitle', () => {
  afterEach(resetEntities)

  it("answers the record's own title", () => {
    putEntities('chat', [chatEntity({ id: 'chat-1', title: 'repochat-RN' })])
    expect(titleOf('chat-1')).toBe('repochat-RN')
  })

  it.each([
    ['UNTITLED_CHAT_LABEL for a record that is here and has no title', '', UNTITLED_CHAT_LABEL],
    ['null, not UNTITLED_CHAT_LABEL, when no record is held', undefined, null],
  ])('answers %s', (_name, title, expected) => {
    if (title !== undefined) putEntities('chat', [chatEntity({ id: 'chat-1', title })])
    expect(titleOf('chat-1')).toBe(expected)
  })
})
