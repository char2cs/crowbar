import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TableToolbarActionGroup } from '@/components/ui/table/action/table-toolbar-action-group'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { Toolbar } from '@/components/ui/toolbar/toolbar'

describe('TableToolbarActionGroup', () => {
  it.each([[1], [2], [3]])('renders %i action buttons that fire their own handler', (count) => {
    const handlers = Array.from({ length: count }, () => vi.fn())
    const actions = handlers.map((onClick, index) => ({
      icon: <span>{`icon-${index}`}</span>,
      onClick,
      tooltip: `action-${index}`,
    }))

    render(
      <TooltipProvider>
        <Toolbar>
          <TableToolbarActionGroup actions={actions} />
        </Toolbar>
      </TooltipProvider>,
    )
    const buttons = screen.getAllByRole('button')
    fireEvent.click(buttons[count - 1] as HTMLElement)

    expect(buttons).toHaveLength(count)
    expect(handlers[count - 1]).toHaveBeenCalledTimes(1)
    handlers.slice(0, count - 1).forEach((handler) => expect(handler).not.toHaveBeenCalled())
  })
})
