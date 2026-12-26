import { describe, expect, it, vi } from 'vitest'
import { choiceFlow } from '@/features/agent/composer/choice/flow/choice-flow'
import type { StepPosition } from '@/features/agent/composer/choice/option/step-position'

const position = (index: number, total: number): StepPosition => ({
  index,
  total,
  noun: 'request',
  onPrev: vi.fn(),
  onNext: vi.fn(),
})

function scope(patch: { position?: StepPosition; questionCount?: number; step?: number }) {
  return { questionCount: 0, step: 0, goToStep: vi.fn(), position: undefined, ...patch }
}

describe('choiceFlow', () => {
  it('has no stepping for a card with at most one question and no outer position', () => {
    expect(choiceFlow(scope({ questionCount: 1 }))).toEqual({
      stepping: undefined,
      ahead: 0,
      skip: undefined,
      ownsSteps: false,
    })
  })

  it('steps through its own questions when there is no outer position', () => {
    const goToStep = vi.fn()
    const flow = choiceFlow({ ...scope({ questionCount: 3, step: 1 }), goToStep })

    expect(flow.ownsSteps).toBe(true)
    expect(flow.stepping).toMatchObject({ index: 1, total: 3, noun: 'question' })
    flow.stepping?.onPrev()
    flow.stepping?.onNext()
    expect(goToStep.mock.calls).toEqual([[0], [2]])
  })

  it.each([
    [0, 5, 2],
    [3, 5, 1],
    [4, 5, 0],
    [0, 2, 1],
  ])('peeks at most two ahead from %i of %i: %i', (step, questionCount, ahead) => {
    expect(choiceFlow(scope({ questionCount, step })).ahead).toBe(ahead)
  })

  it('lets the outer position win over the card’s own questions', () => {
    const outer = position(0, 4)
    const flow = choiceFlow(scope({ position: outer, questionCount: 3 }))

    expect(flow).toMatchObject({ stepping: outer, ahead: 2, ownsSteps: false })
  })

  it.each([
    ['inside its own questions', { questionCount: 3, step: 0 }, true],
    ['on its last own question', { questionCount: 3, step: 2 }, false],
  ])('skips %s: %s', (_, patch, canSkip) => {
    expect(choiceFlow(scope(patch)).skip !== undefined).toBe(canSkip)
  })

  it('skips through the outer position until its last step', () => {
    const middle = position(1, 3)
    const last = position(2, 3)

    expect(choiceFlow(scope({ position: middle })).skip).toBe(middle.onNext)
    expect(choiceFlow(scope({ position: last })).skip).toBeUndefined()
  })
})
