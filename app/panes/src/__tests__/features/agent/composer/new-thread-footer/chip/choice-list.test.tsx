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
})
