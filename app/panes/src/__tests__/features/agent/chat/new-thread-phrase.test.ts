import { describe, expect, it } from 'vitest'
import { newThreadPhrase } from '@/features/agent/chat/new-thread-phrase'

describe('newThreadPhrase', () => {
  it.each([
    [0, 'What’s on your mind?'],
    [0.2, 'What are we building?'],
    [0.4, 'Where shall we start?'],
    [0.6, 'What needs doing?'],
    [0.999, 'Got something broken?'],
  ])('draws a phrase for %s', (draw, phrase) => expect(newThreadPhrase(() => draw)).toBe(phrase))
})
