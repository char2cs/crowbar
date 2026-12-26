import { describe, expect, it } from 'vitest'
import { reasoningHeadline } from '@/features/agent/activity/lib/reasoning-headline'

describe('reasoningHeadline', () => {
  it.each([
    {
      name: 'takes a bold first line as the headline and leaves the rest as the body',
      text: '**Reading the config**\nIt sets *two* flags.',
      headline: 'Reading the config',
      body: 'It sets two flags.',
    },
    {
      name: 'takes the first line of plain text as the headline',
      text: 'Checking the tests\nThen the build.',
      headline: 'Checking the tests',
      body: 'Then the build.',
    },
    {
      name: 'has no body when there is one line only',
      text: '  Just thinking',
      headline: 'Just thinking',
      body: '',
    },
    {
      name: 'strips emphasis marks from the headline',
      text: '***Loud*** start',
      headline: 'Loud start',
      body: '',
    },
  ])('$name', ({ text, headline, body }) => {
    expect(reasoningHeadline(text)).toEqual({ headline, body })
  })
})
