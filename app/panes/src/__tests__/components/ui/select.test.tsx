import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Select, SelectContent } from '@/components/ui/select'
import { SelectItem } from '@/components/ui/select-item'
import { SelectTrigger } from '@/components/ui/select-trigger'
import { SelectValue } from '@/components/ui/select-value'

function renderSelect(onValueChange = (_onValueChange = vi.fn()), value = 'apple') {
  render(
    <Select value={value} onValueChange={onValueChange}>
      <SelectTrigger aria-label="Fruit">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="apple">Apple</SelectItem>
        <SelectItem value="pear">Pear</SelectItem>
      </SelectContent>
    </Select>,
  )

  return onValueChange
}

describe('Select', () => {
  it.each([['apple'], ['pear']])('shows the chosen value %s on its trigger', (value) => {
    renderSelect(vi.fn(), value)

    expect(screen.getByRole('combobox', { name: 'Fruit' })).toHaveTextContent(value)
  })
})
