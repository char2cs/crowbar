import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MenuSearch } from '@/components/ui/dropdown/menu-search'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

describe('MenuSearch', () => {
  it('is a text field with a search icon that passes what is typed and pressed on', () => {
    const onChange = vi.fn()
    const onKeyDown = vi.fn()
    const view = render(
      <MenuSearch
        aria-label="Find"
        placeholder="Search"
        onChange={onChange}
        onKeyDown={onKeyDown}
      />,
    )
    const field = screen.getByRole('textbox', { name: 'Find' }) as HTMLInputElement

    fireEvent.change(field, { target: { value: 'ma' } })
    fireEvent.keyDown(field, { key: 'ArrowDown' })

    expect(field.placeholder).toBe('Search')
    expect(view.container.querySelector('svg')).toBeTruthy()
    expect(onChange).toHaveBeenCalledOnce()
    expect(onKeyDown).toHaveBeenCalledOnce()
  })
})

it('takes a searched name literally', () => {
  render(<MenuSearch aria-label="Find" />)
  expectLiteralText(screen.getByRole('textbox', { name: 'Find' }))
})
