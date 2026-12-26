import { CheckIcon, LockIcon } from '@phosphor-icons/react'
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChoiceList } from '@/features/agent/composer/new-thread-footer/chip/choice-list'

const choices = [
  { value: 'a', label: 'Alpha', enabled: true },
  { value: 'b', label: 'Beta', enabled: true },
]

describe('ChoiceList', () => {
  it('picks by Enter from what the search left', () => {
    const onPick = vi.fn()
    render(
      <ChoiceList
        label="Branch"
        choices={choices}
        held={new Set()}
        multiple={false}
        searched
        onPick={onPick}
        focusOnShow={() => {}}
      />,
    )
    const search = screen.getByRole('textbox', { name: 'Search Branch' })

    fireEvent.change(search, { target: { value: 'be' } })
    fireEvent.keyDown(search, { key: 'Enter' })

    expect(screen.getAllByRole('option')).toHaveLength(1)
    expect(onPick).toHaveBeenCalledExactlyOnceWith(choices[1])
  })

  it.each([
    ['check', CheckIcon],
    ['lock', LockIcon],
  ])('draws the %s glyph a choice names', (icon, Glyph) => {
    render(
      <ChoiceList
        label="Branch"
        choices={[{ value: 'main', label: 'main', icon, enabled: false }]}
        held={new Set()}
        multiple={false}
        searched={false}
        onPick={() => {}}
        focusOnShow={() => {}}
      />,
    )
    const expected = render(<Glyph />).container.querySelector('svg')!

    const drawn = screen.getByRole('option', { name: 'main' }).querySelector('svg')

    expect(drawn?.innerHTML).toBe(expected.innerHTML)
  })
})
