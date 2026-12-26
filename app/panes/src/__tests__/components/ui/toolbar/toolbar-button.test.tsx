import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'

function renderButton(props: React.ComponentProps<typeof ToolbarButton>) {
  return render(
    <TooltipProvider>
      <Toolbar>
        <ToolbarButton {...props} />
      </Toolbar>
    </TooltipProvider>,
  )
}

describe('ToolbarButton', () => {
  it('renders its children and fires onClick', () => {
    const onClick = vi.fn()
    renderButton({ children: 'Bold', onClick })

    fireEvent.click(screen.getByRole('button', { name: 'Bold' }))

    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('is a toggle reporting pressed=%s', (pressed, expected) => {
    renderButton({ children: 'Bold', pressed })

    expect(screen.getByRole('button', { name: 'Bold' })).toHaveAttribute('aria-pressed', expected)
  })

  it('is not a toggle without pressed', () => {
    renderButton({ children: 'Bold' })

    expect(screen.getByRole('button', { name: 'Bold' })).not.toHaveAttribute('aria-pressed')
  })

  it('renders a caret next to a dropdown toggle label', () => {
    const { container } = renderButton({ children: 'Font', isDropdown: true, pressed: false })

    expect(screen.getByRole('button', { name: 'Font' })).toBeInTheDocument()
    expect(container.querySelector('[data-icon]')).not.toBeNull()
  })

  it('shows the tooltip on hover', async () => {
    const user = userEvent.setup()
    renderButton({ children: 'Bold', tooltip: 'Make bold' })

    await user.hover(screen.getByRole('button', { name: 'Bold' }))

    expect(await screen.findByText('Make bold')).toBeInTheDocument()
  })

  it('does not fire onClick while disabled', () => {
    const onClick = vi.fn()
    renderButton({ children: 'Bold', disabled: true, onClick })

    fireEvent.click(screen.getByRole('button', { name: 'Bold' }))

    expect(onClick).not.toHaveBeenCalled()
  })
})
