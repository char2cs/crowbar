import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

describe('TooltipProvider', () => {
  it.each([['one'], ['two']])('renders its children (%s)', (text) => {
    const { getByText } = render(
      <TooltipProvider>
        <span>{text}</span>
      </TooltipProvider>,
    )

    expect(getByText(text)).toBeInTheDocument()
  })
})
