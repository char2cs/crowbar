import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Checkbox } from '@/components/ui/toggle/checkbox'

describe('Checkbox', () => {
  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('reflects checked=%s in aria-checked', (checked, expected) => {
    const { getByRole } = render(<Checkbox checked={checked} ariaLabel="agree" />)

    expect(getByRole('checkbox', { name: 'agree' })).toHaveAttribute('aria-checked', expected)
  })

  it('reports the next state through onChange when clicked', () => {
    const onChange = vi.fn()
    const { getByRole } = render(<Checkbox checked={false} onChange={onChange} ariaLabel="agree" />)

    fireEvent.click(getByRole('checkbox', { name: 'agree' }))

    expect(onChange).toHaveBeenCalledWith(true, expect.anything())
  })
})
