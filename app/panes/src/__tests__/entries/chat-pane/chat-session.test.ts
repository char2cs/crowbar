import { describe, expect, it } from 'vitest'
import { chatSession } from '@/entries/chat-pane/chat-session'

const EMPTY = {
  chatId: null,
  seat: 0,
  active: false,
  surface: 'pane',
  awaiting: false,
} as const

describe('chatSession', () => {
  it('starts with no chat and an inactive pane, and holds what it is told', () => {
    expect(chatSession.getState()).toEqual(EMPTY)
    const told = {
      chatId: 'c1',
      seat: 1,
      active: true,
      surface: 'modal',
      awaiting: true,
    } as const
    chatSession.setState(told)
    expect(chatSession.getState()).toEqual(told)
    chatSession.setState(EMPTY)
  })
})
