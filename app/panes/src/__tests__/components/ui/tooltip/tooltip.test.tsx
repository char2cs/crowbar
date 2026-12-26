import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Tooltip from '@/components/ui/tooltip/tooltip'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

describe('Tooltip', () => {
  it.each([['Save'], ['Open']])('wraps its trigger content (%s)', (label) => {
    render(
      <TooltipProvider>
        <Tooltip content="hint">
          <button>{label}</button>
        </Tooltip>
      </TooltipProvider>,
    )

    expect(screen.getByRole('button', { name: label })).toBeInTheDocument()
  })
})
