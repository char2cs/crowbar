import { beforeEach, describe, expect, it } from 'vitest'
import {
  attemptDraft,
  forgetDraftAttempt,
} from '@/features/agent/composer/draft/persist/draft-attempt'

beforeEach(() => localStorage.clear())

describe('a draft that is sent', () => {
  it.each([
    { name: 'the same again', draft: 'd1', content: 'hello', isSame: true },
    { name: 'something else', draft: 'd1', content: 'other', isSame: false },
    { name: 'another draft', draft: 'd2', content: 'hello', isSame: false },
  ])('is one thread or two: $name', ({ draft, content, isSame }) => {
    const first = attemptDraft('d1', 'hello')
    expect(attemptDraft(draft, content) === first).toBe(isSame)
  })

  it('is a new thread once the first one is settled', () => {
    const first = attemptDraft('d1', 'hello')
    forgetDraftAttempt('d1')
    expect(attemptDraft('d1', 'hello')).not.toBe(first)
  })
})
