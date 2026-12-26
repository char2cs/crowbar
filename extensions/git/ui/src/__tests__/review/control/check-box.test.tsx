import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { CheckBox } from '@/review/control/check-box'

describe('CheckBox', () => {
  it.each([
    ['unchecked', false, false, null],
    ['checked', true, false, 'check'],
    ['mixed', false, true, 'mixed'],
  ])('draws its own %s state over a real check box', (_name, checked, mixed, mark) => {
    const { container } = render(
      <CheckBox aria-label="Viewed" checked={checked} mixed={mixed} onChange={vi.fn()} />,
    )

    const box = screen.getByRole<HTMLInputElement>('checkbox', { name: 'Viewed' })
    expect([box.checked, box.indeterminate]).toEqual([checked, mixed])
    expect(container.querySelector('[data-mark]')?.getAttribute('data-mark') ?? null).toBe(mark)
  })

  it('reports a click on the real control', () => {
    const onChange = vi.fn()
    render(<CheckBox aria-label="Viewed" checked={false} onChange={onChange} />)

    fireEvent.click(screen.getByRole('checkbox'))

    expect(onChange).toHaveBeenCalledOnce()
  })
})
