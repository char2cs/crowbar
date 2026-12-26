import { beforeEach, describe, expect, it } from 'vitest'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'

const pending = () => [...pendingChatSurfaces.getState().pending]

beforeEach(() => {
  for (const id of pending()) pendingChatSurfaces.getState().end(id)
})

describe('pendingChatSurfaces', () => {
  it('tracks the panes whose chat surface is still loading', () => {
    pendingChatSurfaces.getState().begin('p1')
    pendingChatSurfaces.getState().begin('p2')
    pendingChatSurfaces.getState().end('p1')
    expect(pending()).toEqual(['p2'])
  })

  it.each([
    ['beginning a pane already pending', 'begin'],
    ['ending a pane that is not pending', 'end'],
  ] as const)('%s keeps the same state object', (_, gesture) => {
    pendingChatSurfaces.getState().begin('p1')
    const before = pendingChatSurfaces.getState().pending
    pendingChatSurfaces.getState()[gesture](gesture === 'begin' ? 'p1' : 'other')
    expect(pendingChatSurfaces.getState().pending).toBe(before)
  })
})
