import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Radio } from '@/components/ui/toggle/radio'
import { RadioGroup } from '@/components/ui/toggle/radio-group'

describe('RadioGroup', () => {
  it.each([['one'], ['two']])('renders a radiogroup that holds the radios (%s)', (label) => {
    render(
      <RadioGroup aria-label={label}>
        <Radio value="a" aria-label="first" />
      </RadioGroup>,
    )

    expect(screen.getByRole('radiogroup', { name: label })).toContainElement(
      screen.getByRole('radio', { name: 'first' }),
    )
  })
})
