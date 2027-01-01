import { describe, expect, it } from 'vitest'
import {
  isDraftChatId,
  newDraftChatId,
  placedDraftChatId,
  placesOfDraft,
} from '@/features/agent/lib/chat/draft-chat'

describe('draft chat ids', () => {
  it('mints a fresh id that reads back as a draft', () => {
    const id = newDraftChatId()
    expect(isDraftChatId(id)).toBe(true)
    expect(newDraftChatId()).not.toBe(id)
  })

  it.each([undefined, null, '', 'chat-1'])('does not take %j for a draft', (id) => {
    expect(isDraftChatId(id)).toBe(false)
  })

  it('names the places of a draft again, and none for one that has no place', () => {
    const place = { spaceId: 's1', folderId: '', parentThreadId: 'c1', mode: 'new' }
    const named = { space: 's1', folder: '', thread: 'c1' }
    expect(placesOfDraft(placedDraftChatId(place))).toEqual(named)
    expect(placesOfDraft(newDraftChatId())).toBeNull()
  })
})
