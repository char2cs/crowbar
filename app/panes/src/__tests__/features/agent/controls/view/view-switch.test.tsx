import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ViewSwitch } from '@/features/agent/controls/view/view-switch'

describe('ViewSwitch', () => {
  it('names both views, marks the current one and switches on click', () => {
    const onSelect = vi.fn()
    render(<ViewSwitch presentation="chat" onSelect={onSelect} />)
    expect(screen.getByRole('tablist', { name: 'View' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Chat' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'Terminal' })).toHaveAttribute('aria-selected', 'false')
    fireEvent.click(screen.getByRole('tab', { name: 'Terminal' }))
    expect(onSelect).toHaveBeenCalledWith('terminal')
  })

  it('moves between the segments with the arrow keys', async () => {
    const onSelect = vi.fn()
    render(<ViewSwitch presentation="chat" onSelect={onSelect} />)
    await userEvent.click(screen.getByRole('tab', { name: 'Chat' }))
    await userEvent.keyboard('{ArrowRight}')
    expect(onSelect).toHaveBeenCalledWith('terminal')
  })

  it.each([
    {
      name: 'the terminal while the provider cannot hand a live turn over',
      presentation: 'chat',
      blocked: true,
      tab: 'Terminal',
      disabled: true,
    },
    {
      name: 'the chat you would move to from a blocked terminal',
      presentation: 'terminal',
      blocked: true,
      tab: 'Chat',
      disabled: true,
    },
    {
      name: 'nothing when a handover is possible',
      presentation: 'chat',
      blocked: false,
      tab: 'Chat',
      disabled: false,
    },
  ] as const)('disables $name', ({ presentation, blocked, tab, disabled }) => {
    render(<ViewSwitch presentation={presentation} handoverBlocked={blocked} onSelect={vi.fn()} />)
    const found = screen.getByRole('tab', { name: tab })
    expect(found.getAttribute('aria-disabled') === 'true').toBe(disabled)
  })

  it('offers the diagnostic Split segment only when enabled', () => {
    const onSelect = vi.fn()
    const { rerender } = render(<ViewSwitch presentation="chat" onSelect={onSelect} />)
    expect(screen.queryByRole('tab', { name: 'Split' })).toBeNull()
    rerender(<ViewSwitch presentation="chat" splitEnabled onSelect={onSelect} />)
    fireEvent.click(screen.getByRole('tab', { name: 'Split' }))
    expect(onSelect).toHaveBeenCalledWith('split')
  })
})
