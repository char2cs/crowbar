import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Popover } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'

describe('PopoverTrigger', () => {
  it.each([['Open'], ['Toggle']])('renders a trigger button labelled %s', (label) => {
    const { getByRole } = render(
      <Popover>
        <PopoverTrigger>{label}</PopoverTrigger>
      </Popover>,
    )

    expect(getByRole('button', { name: label })).toHaveAttribute('data-slot', 'popover-trigger')
  })
})
