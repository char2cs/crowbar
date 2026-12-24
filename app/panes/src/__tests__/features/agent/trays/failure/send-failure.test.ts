import { describe, expect, it } from 'vitest'
import { describeSendFailure } from '@/features/agent/trays/failure/send-failure'

describe('describeSendFailure', () => {
  it.each([
    { code: 'session_lost', headline: 'The session was lost', final: true },
    {
      code: 'prompt_submit_unsupported',
      headline: 'This agent can’t take typed messages here',
      final: true,
    },
    { code: 'too_large', headline: 'Your message is too large to send', final: true },
    { code: 'conflict', headline: 'Your message was not sent', final: false },
    { code: undefined, headline: 'Your message was not sent', final: false },
  ] as const)('explains $code as "$headline"', ({ code, headline, final }) => {
    const text = describeSendFailure({ code })
    expect(text.headline).toBe(headline)
    expect(text.final).toBe(final)
    expect(text.hint).not.toBe('')
  })

  it.each(['agent_not_started', 'failed_dependency'] as const)(
    'says why the agent never started for %s, before its row arrives',
    (code) => {
      const text = describeSendFailure({ code, error: 'This thread’s folder no longer exists: /x' })
      expect(text).toEqual({
        headline: 'Your message was not sent',
        hint: 'This thread’s folder no longer exists: /x',
        final: false,
      })
    },
  )
})
