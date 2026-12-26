import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Radio } from '@/components/ui/toggle/radio'
import { RadioGroup } from '@/components/ui/toggle/radio-group'

describe('Radio', () => {
  it.each([
    ['a', 'true', 'false'],
    ['b', 'false', 'true'],
  ])(
    'with value %s selected, marks the right radio as checked',
    (value, firstChecked, secondChecked) => {
      render(
        <RadioGroup value={value}>
          <Radio value="a" aria-label="first" />
          <Radio value="b" aria-label="second" />
        </RadioGroup>,
      )

      expect(screen.getByRole('radio', { name: 'first' })).toHaveAttribute(
        'aria-checked',
        firstChecked,
      )
      expect(screen.getByRole('radio', { name: 'second' })).toHaveAttribute(
        'aria-checked',
        secondChecked,
      )
    },
  )

  it('reports the chosen value to the group', () => {
    const onValueChange = vi.fn()
    render(
      <RadioGroup value="a" onValueChange={onValueChange}>
        <Radio value="a" aria-label="first" />
        <Radio value="b" aria-label="second" />
      </RadioGroup>,
    )

    fireEvent.click(screen.getByRole('radio', { name: 'second' }))

    expect(onValueChange).toHaveBeenCalledWith('b', expect.anything())
  })
})
