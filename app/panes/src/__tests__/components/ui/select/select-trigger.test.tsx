import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Select } from '@/components/ui/select/select'
import { SelectTrigger } from '@/components/ui/select/select-trigger'

describe('SelectTrigger', () => {
  it.each([['sm'], ['default'], ['lg']] as const)(
    'renders a combobox trigger of size %s',
    (size) => {
      render(
        <Select>
          <SelectTrigger size={size} aria-label="Fruit">
            pick
          </SelectTrigger>
        </Select>,
      )

      expect(screen.getByRole('combobox', { name: 'Fruit' })).toHaveAttribute(
        'data-slot',
        'select-trigger',
      )
    },
  )
})
