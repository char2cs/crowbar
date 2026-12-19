import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ChoiceStepper } from '@/features/agent/composer/choice/request/choice-stepper'

function draw(index: number, total: number, noun: 'request' | 'question' = 'request') {
  const onPrev = vi.fn()
  const onNext = vi.fn()
  render(<ChoiceStepper index={index} total={total} onPrev={onPrev} onNext={onNext} noun={noun} />)
  return { onPrev, onNext }
}

describe('ChoiceStepper', () => {
  it.each([
    [0, 3, '1 of 3'],
    [2, 3, '3 of 3'],
  ])('reads step %i of %i as "%s"', (index, total, text) => {
    draw(index, total)

    expect(screen.getByTestId('agent-choice-position')).toHaveTextContent(text)
  })

  it.each([
    [0, 3, true, false],
    [1, 3, false, false],
    [2, 3, false, true],
    [0, 1, true, true],
  ])('at %i of %i, previous disabled=%s and next disabled=%s', (index, total, prev, next) => {
    draw(index, total, 'question')

    expect(screen.getByRole('button', { name: 'Previous question' }).hasAttribute('disabled')).toBe(
      prev,
    )
    expect(screen.getByRole('button', { name: 'Next question' }).hasAttribute('disabled')).toBe(
      next,
    )
  })

  it('marks the dots done, current and ahead', () => {
    const { container } = render(
      <ChoiceStepper index={1} total={3} onPrev={vi.fn()} onNext={vi.fn()} noun="request" />,
    )
    const dots = Array.from(container.querySelectorAll('.rq-dots i'))

    expect(dots.map((dot) => [dot.hasAttribute('data-done'), dot.hasAttribute('data-on')])).toEqual(
      [
        [true, false],
        [false, true],
        [false, false],
      ],
    )
  })

  it.each([
    ['Previous request', 'onPrev'],
    ['Next request', 'onNext'],
  ] as const)('%s calls %s', async (name, handler) => {
    const calls = draw(1, 3)

    await userEvent.setup().click(screen.getByRole('button', { name }))

    expect(calls[handler]).toHaveBeenCalledTimes(1)
  })
})
