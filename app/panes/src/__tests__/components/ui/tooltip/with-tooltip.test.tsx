import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'

describe('WithTooltip', () => {
  it.each([['Copy'], ['Paste']])('keeps its trigger usable (%s)', (label) => {
    render(
      <TooltipProvider>
        <WithTooltip trigger={<button>{label}</button>} content="hint" />
      </TooltipProvider>,
    )

    expect(screen.getByRole('button', { name: label })).toBeInTheDocument()
  })

  it('shows its content on hover', async () => {
    const user = userEvent.setup()
    render(
      <TooltipProvider>
        <WithTooltip trigger={<button>Copy</button>} content="Copy to clipboard" delay={0} />
      </TooltipProvider>,
    )

    await user.hover(screen.getByRole('button', { name: 'Copy' }))

    expect(await screen.findByText('Copy to clipboard')).toBeInTheDocument()
  })
})
