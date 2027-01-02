import { describe, expect, it } from 'vitest'
import { queueHoldWords } from '@/features/agent/trays/queue/queue-hold-words'

describe('queueHoldWords', () => {
  it.each([
    { hold: { reason: 'daemon_restart' }, words: /was restarted on this computer/ },
    { hold: { reason: 'at_terminal' }, words: /open in the terminal/ },
    { hold: { reason: 'stopped' }, words: /^You stopped the agent/ },
    {
      hold: { reason: 'request_outcome_uncertain', detail: 'It is not known' },
      words: /^Your next message may have reached the agent\. Look at the chat/,
    },
    { hold: { reason: 'session_lost' }, words: /Start a new conversation/ },
    { hold: { reason: 'conflict', detail: '@Plan was removed.' }, words: /@Plan was removed\.$/ },
    { hold: { reason: 'some_new_code' }, words: /^Your next message could not be sent\.$/ },
    { hold: {}, words: /^Your next message could not be sent\.$/ },
  ])('says $hold in plain words', ({ hold, words }) => {
    expect(queueHoldWords(hold)).toMatch(words)
  })
})
