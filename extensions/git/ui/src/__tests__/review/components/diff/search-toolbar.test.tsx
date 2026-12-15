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
  it('shows the position', () => {
    renderToolbar()

    expect(screen.getByText('2/5')).toBeTruthy()
  })

  it.each([
    { button: 'Previous match', handler: 'onMove', args: [-1] },
    { button: 'Next match', handler: 'onMove', args: [1] },
    { button: 'Match case', handler: 'onToggleCase', args: [] },
    { button: 'Use regular expression', handler: 'onToggleRegex', args: [] },
    { button: 'Close search', handler: 'onClose', args: [] },
  ] as const)('the $button button reports through $handler', ({ button, handler, args }) => {
    const handlers = renderToolbar()

    fireEvent.click(screen.getByRole('button', { name: button }))

    expect(handlers[handler]).toHaveBeenCalledTimes(1)
    expect(handlers[handler].mock.calls[0].slice(0, args.length)).toEqual(args)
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
