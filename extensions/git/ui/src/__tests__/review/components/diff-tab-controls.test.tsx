import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { DiffTabControls } from '@/review/components/diff-tab-controls'

describe('DiffTabControls', () => {
  it('reports layout changes and search toggles', () => {
    const onDiffStyleChange = vi.fn()
    const onToggleSearch = vi.fn()
    render(
      <DiffTabControls
        diffStyle="split"
        searchOpen={false}
        onDiffStyleChange={onDiffStyleChange}
        onToggleSearch={onToggleSearch}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Inline diff' }))
    fireEvent.click(screen.getByRole('button', { name: 'Find in diff' }))

    expect(onDiffStyleChange).toHaveBeenCalledWith('unified')
    expect(onToggleSearch).toHaveBeenCalledTimes(1)
  })

  it.each([true, false])('shows the search button as pressed=%s', (searchOpen) => {
    render(
      <DiffTabControls
        diffStyle="split"
        searchOpen={searchOpen}
        onDiffStyleChange={vi.fn()}
        onToggleSearch={vi.fn()}
      />,
    )

    expect(screen.getByRole('button', { name: 'Find in diff' }).getAttribute('aria-pressed')).toBe(
      String(searchOpen),
    )
  })
})
