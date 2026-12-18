import { describe, expect, it } from 'vitest'
import { chatSession } from '@/entries/chat-pane/chat-session'
import { NO_DRAFT } from '@/entries/document/draft-target'

const EMPTY = {
  chatId: null,
  active: false,
  surface: 'pane',
  awaiting: false,
  draft: NO_DRAFT,
} as const

describe('chatSession', () => {
  it('starts with no chat and an inactive pane, and holds what it is told', () => {
    expect(chatSession.getState()).toEqual(EMPTY)
    const told = {
      chatId: 'c1',
      active: true,
      surface: 'modal',
      awaiting: true,
      draft: { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' },
    } as const
    chatSession.setState(told)
    expect(chatSession.getState()).toEqual(told)
    chatSession.setState(EMPTY)
  })
})
