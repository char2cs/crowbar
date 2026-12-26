import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TableToolbarActionButton } from '@/components/ui/table/action/table-toolbar-action-button'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { Toolbar } from '@/components/ui/toolbar/toolbar'

function renderButton(onClick?: VoidFunction) {
  return render(
    <TooltipProvider>
      <Toolbar>
        <TableToolbarActionButton icon={<span>icon</span>} tooltip="Merge" onClick={onClick} />
      </Toolbar>
    </TooltipProvider>,
  )
}

describe('TableToolbarActionButton', () => {
  it('shows its icon and calls onClick', () => {
    const onClick = vi.fn()
    renderButton(onClick)

    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByText('icon')).toBeInTheDocument()
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('keeps editor focus by cancelling mouse down', () => {
    renderButton()

    const notCancelled = fireEvent.mouseDown(screen.getByRole('button'))

    expect(notCancelled).toBe(false)
  })
})
