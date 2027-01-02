import { describe, expect, it } from 'vitest'
import { describeSendFailure } from '@/features/agent/trays/failure/send-failure'

describe('describeSendFailure', () => {
  it.each([
    { code: 'session_lost', headline: 'The session was lost' },
    {
      code: 'prompt_submit_unsupported',
      headline: 'This agent can’t take typed messages here',
    },
    { code: 'too_large', headline: 'Your message is too large to send' },
    { code: 'chat_busy', headline: 'Your message was not sent' },
    {
      code: 'request_outcome_uncertain',
      headline: 'It is not clear if your message arrived',
    },
    { code: 'conflict', headline: 'Your message was not sent' },
    { code: undefined, headline: 'Your message was not sent' },
  ] as const)('explains $code as "$headline"', ({ code, headline }) => {
    const text = describeSendFailure({ code, message: 'fetch failed: ECONNRESET' })
    expect(text.headline).toBe(headline)
    expect(text.hint).not.toContain('ECONNRESET')
    expect(text.hint).not.toBe('')
  })

  it.each(['agent_not_started', 'failed_dependency'] as const)(
    'says why the agent never started for %s, before its row arrives',
    (code) => {
      const text = describeSendFailure({
        code,
        message: 'This thread’s folder no longer exists: /x',
      })
      expect(text).toEqual({
        headline: 'Your message was not sent',
        hint: 'This thread’s folder no longer exists: /x',
      })
    },
  )
})
