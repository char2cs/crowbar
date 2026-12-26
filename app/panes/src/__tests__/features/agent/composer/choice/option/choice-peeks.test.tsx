import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChoicePeeks } from '@/features/agent/composer/choice/option/choice-peeks'

describe('ChoicePeeks', () => {
  it.each([
    [0, 0, 0],
    [1, 1, 0],
    [2, 2, 1],
    [5, 2, 1],
  ])('shows %i requests ahead as %i peeks of which %i is far', (ahead, peeks, far) => {
    const { container } = render(<ChoicePeeks ahead={ahead} />)

    expect(container.querySelectorAll('.rq-peek')).toHaveLength(peeks)
    expect(container.querySelectorAll('[data-far]')).toHaveLength(far)
  })
})
