import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CopyButton } from '@/components/ui/button/copy-button'

describe('CopyButton', () => {
  let writeText: ReturnType<typeof vi.fn>

  beforeEach(() => {
    vi.useFakeTimers()
    writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it.each([
    ['a string', 'plain text', 'plain text'],
    ['a function', () => 'computed text', 'computed text'],
  ])('copies the value given as %s', (_name, value, copied) => {
    render(<CopyButton value={value} />)

    fireEvent.click(screen.getByRole('button', { name: 'Copy' }))

    expect(writeText).toHaveBeenCalledExactlyOnceWith(copied)
  })

  it('goes back to the copy icon after the confirmation lapses', () => {
    const { container } = render(<CopyButton value="x" />)
    const before = container.querySelector('svg')?.innerHTML

    fireEvent.click(screen.getByRole('button', { name: 'Copy' }))
    const confirmed = container.querySelector('svg')?.innerHTML
    act(() => {
      vi.advanceTimersByTime(2000)
    })

    expect(confirmed).not.toBe(before)
    expect(container.querySelector('svg')?.innerHTML).toBe(before)
  })
})
