import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { PhoneSection } from '@/changes/phone/card/phone-section'

describe('PhoneSection', () => {
  it.each([
    [false, null],
    [true, 'inside'],
  ])('shows what it holds only when open is %s', (open, shown) => {
    render(
      <PhoneSection title="Commit" open={open} onToggle={() => {}}>
        inside
      </PhoneSection>,
    )
    const head = screen.getByRole('button', { name: 'Commit' })
    expect(head.getAttribute('aria-expanded')).toBe(String(open))
    expect(screen.queryByText('inside')?.textContent ?? null).toBe(shown)
  })

  it('asks to be turned on a tap', () => {
    const toggle = vi.fn()
    render(
      <PhoneSection title="Commit" open={false} onToggle={toggle}>
        inside
      </PhoneSection>,
    )
    fireEvent.click(screen.getByRole('button'))
    expect(toggle).toHaveBeenCalled()
  })
})
