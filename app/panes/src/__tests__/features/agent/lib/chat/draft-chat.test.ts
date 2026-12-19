import { describe, expect, it } from 'vitest'
import { isDraftChatId, newDraftChatId } from '@/features/agent/lib/chat/draft-chat'

describe('draft chat ids', () => {
  it('mints a fresh id that reads back as a draft', () => {
    const id = newDraftChatId()
    expect(isDraftChatId(id)).toBe(true)
    expect(newDraftChatId()).not.toBe(id)
  })

  it.each([undefined, null, '', 'chat-1'])('does not take %j for a draft', (id) => {
    expect(isDraftChatId(id)).toBe(false)
  })
})
