import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Select } from '@/components/ui/select/select'
import { SelectValue } from '@/components/ui/select/select-value'

describe('SelectValue', () => {
  it.each([['Pick one'], ['Choose']])(
    'shows the placeholder %s until something is chosen',
    (placeholder) => {
      render(
        <Select>
          <SelectValue placeholder={placeholder} />
        </Select>,
      )

      expect(screen.getByText(placeholder)).toHaveAttribute('data-slot', 'select-value')
    },
  )
})
