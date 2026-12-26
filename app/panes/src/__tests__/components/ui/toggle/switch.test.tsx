import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Switch } from '@/components/ui/toggle/switch'

describe('Switch', () => {
  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('reflects checked=%s', (checked, expected) => {
    const { getByRole } = render(<Switch checked={checked} />)

    expect(getByRole('switch')).toHaveAttribute('aria-checked', expected)
  })

  it('calls onChange and onCheckedChange with the new state', () => {
    const onChange = vi.fn()
    const onCheckedChange = vi.fn()
    const { getByRole } = render(
      <Switch checked={false} onChange={onChange} onCheckedChange={onCheckedChange} />,
    )

    fireEvent.click(getByRole('switch'))

    expect(onChange).toHaveBeenCalledWith(true)
    expect(onCheckedChange).toHaveBeenCalledWith(true, expect.anything())
  })
})
