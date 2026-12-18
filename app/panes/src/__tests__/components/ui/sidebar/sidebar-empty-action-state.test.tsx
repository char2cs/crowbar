import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SidebarEmptyActionState } from '@/components/ui/sidebar/sidebar-empty-action-state'

describe('SidebarEmptyActionState', () => {
  it.each([['Nothing here'], ['No results']])('shows the message %s', (message) => {
    render(<SidebarEmptyActionState message={message} />)

    expect(screen.getByText(message)).toBeInTheDocument()
  })

  it.each([
    ['without an action label', { onAction: vi.fn() }, 0],
    ['without a handler', { actionLabel: 'Retry' }, 0],
    ['with both', { actionLabel: 'Retry', onAction: vi.fn() }, 1],
  ])('renders the action button %s (count %i)', (_name, props, count) => {
    render(<SidebarEmptyActionState message="m" {...props} />)

    expect(screen.queryAllByRole('button')).toHaveLength(count)
  })

  it('runs the action unless it is disabled', () => {
    const onAction = vi.fn()
    render(<SidebarEmptyActionState message="m" actionLabel="Retry" onAction={onAction} />)

    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))

    expect(onAction).toHaveBeenCalledOnce()
  })
})
