import { beforeEach, describe, expect, it } from 'vitest'
import {
  dropAnswerDraft,
  keepAnswerDraft,
  readAnswerDraft,
} from '@/features/agent/composer/draft/persist/answer-draft'

const first = { chatId: 'c1', choiceId: 'q1' }
const second = { chatId: 'c1', choiceId: 'q2' }

beforeEach(() => localStorage.clear())

describe('answer draft', () => {
  it('keeps each choice’s answer apart and merges later picks into it', () => {
    keepAnswerDraft(first, { byQuestion: { a: ['x'] } })
    keepAnswerDraft(first, { step: 1 })
    keepAnswerDraft(second, { step: 2 })

    expect(readAnswerDraft(first)).toEqual({ byQuestion: { a: ['x'] }, step: 1 })
    expect(readAnswerDraft(second)).toEqual({ step: 2 })
  })

  it('leaves nothing stored once every choice is dropped', () => {
    keepAnswerDraft(first, { step: 1 })

    dropAnswerDraft(first)

    expect(readAnswerDraft(first)).toEqual({})
    expect(localStorage.length).toBe(0)
  })
})
