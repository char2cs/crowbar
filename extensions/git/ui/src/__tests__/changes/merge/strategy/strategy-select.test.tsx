import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { StrategySelect } from '@/changes/merge/strategy/strategy-select'

describe('StrategySelect', () => {
  it('offers the three strategies with the current one selected', () => {
    render(<StrategySelect value="squash" onChoose={vi.fn()} />)
    const select = screen.getByRole<HTMLSelectElement>('combobox')
    expect(select.value).toBe('squash')
    expect([...select.options].map((option) => option.textContent)).toEqual([
      'Create a merge commit',
      'Squash and merge',
      'Rebase and merge',
    ])
  })

  it.each(['merge', 'rebase'] as const)('choosing %s reports it', (strategy) => {
    const onChoose = vi.fn()
    render(<StrategySelect value="squash" onChoose={onChoose} />)
    fireEvent.change(screen.getByRole('combobox'), { target: { value: strategy } })
    expect(onChoose).toHaveBeenCalledWith(strategy)
  })
})
