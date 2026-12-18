import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SplitToggleButton } from '@/features/tabs/components/control/split-toggle-button'

describe('SplitToggleButton', () => {
  it.each([
    [true, 'Show chat only'],
    [false, 'Show editor alongside chat'],
  ])('when active=%s it is labelled "%s" and reports its pressed state', (active, label) => {
    render(<SplitToggleButton active={active} onToggle={vi.fn()} />)

    const button = screen.getByRole('button', { name: label })

    expect(button.getAttribute('aria-pressed')).toBe(String(active))
  })

  it('toggles when clicked', () => {
    const onToggle = vi.fn()
    render(<SplitToggleButton active={false} onToggle={onToggle} />)

    fireEvent.click(screen.getByTestId('split-toggle'))

    expect(onToggle).toHaveBeenCalledTimes(1)
  })
})
