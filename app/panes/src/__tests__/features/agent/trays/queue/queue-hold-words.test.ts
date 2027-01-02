import { describe, expect, it } from 'vitest'
import { queueHoldWords } from '@/features/agent/trays/queue/queue-hold-words'

describe('queueHoldWords', () => {
  it.each([
    { hold: { reason: 'daemon_restart' }, words: /was restarted on this computer/ },
    { hold: { reason: 'session_lost' }, words: /Start a new conversation/ },
    { hold: { reason: 'conflict', detail: '@Plan was removed.' }, words: /@Plan was removed\.$/ },
    { hold: { reason: 'some_new_code' }, words: /^Your next message could not be sent\.$/ },
    { hold: {}, words: /^Your next message could not be sent\.$/ },
  ])('says $hold in plain words', ({ hold, words }) => {
    expect(queueHoldWords(hold)).toMatch(words)
  })
})
