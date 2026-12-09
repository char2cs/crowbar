import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SearchToolbar } from '@/review/components/diff/search-toolbar'

function renderToolbar(overrides: Partial<Parameters<typeof SearchToolbar>[0]> = {}) {
  const handlers = {
    onMove: vi.fn(),
    onToggleCase: vi.fn(),
    onToggleRegex: vi.fn(),
    onClose: vi.fn(),
  }
  render(
    <SearchToolbar
      position="2/5"
      hasHits
      caseSensitive={false}
      regex
      {...handlers}
      {...overrides}
    />,
  )
  return handlers
}

describe('SearchToolbar', () => {
  it('shows the position and reports every button', () => {
    const handlers = renderToolbar()

    fireEvent.click(screen.getByRole('button', { name: 'Previous match' }))
    fireEvent.click(screen.getByRole('button', { name: 'Next match' }))
    fireEvent.click(screen.getByRole('button', { name: 'Match case' }))
    fireEvent.click(screen.getByRole('button', { name: 'Use regular expression' }))
    fireEvent.click(screen.getByRole('button', { name: 'Close search' }))

    expect(screen.getByText('2/5')).toBeTruthy()
    expect(handlers.onMove.mock.calls).toEqual([[-1], [1]])
    expect(handlers.onToggleCase).toHaveBeenCalledTimes(1)
    expect(handlers.onToggleRegex).toHaveBeenCalledTimes(1)
    expect(handlers.onClose).toHaveBeenCalledTimes(1)
  })

  it('shows the active toggles as pressed and disables stepping without hits', () => {
    renderToolbar({ hasHits: false })

    expect(screen.getByRole('button', { name: 'Match case' }).getAttribute('aria-pressed')).toBe(
      'false',
    )
    expect(
      screen.getByRole('button', { name: 'Use regular expression' }).getAttribute('aria-pressed'),
    ).toBe('true')
    expect((screen.getByRole('button', { name: 'Next match' }) as HTMLButtonElement).disabled).toBe(
      true,
    )
  })

  it('has no close button when it cannot be closed', () => {
    renderToolbar({ onClose: undefined })

    expect(screen.queryByRole('button', { name: 'Close search' })).toBeNull()
  })
})
