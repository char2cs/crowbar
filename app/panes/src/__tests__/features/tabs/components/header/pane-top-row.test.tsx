import { createRef } from 'react'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PaneTopRow } from '@/features/tabs/components/header/pane-top-row'

function renderRow(overrides: Partial<React.ComponentProps<typeof PaneTopRow>> = {}) {
  return render(
    <PaneTopRow
      rowRef={createRef<HTMLDivElement>()}
      isBottomPane={false}
      isAtLeftEdge={false}
      isAtTopEdge={false}
      {...overrides}
    >
      content
    </PaneTopRow>,
  )
}

describe('PaneTopRow', () => {
  it('carries the window drag region', () => {
    renderRow()
    expect(screen.getByTestId('pane-top-row')).toHaveAttribute('data-tauri-drag-region')
  })

  it('renders its children and tags the row with its pane', () => {
    renderRow({ paneId: 'pane-1' })
    expect(screen.getByText('content')).toBeInTheDocument()
    expect(screen.getByTestId('pane-top-row')).toHaveAttribute('data-tab-bar-pane-id', 'pane-1')
  })

  it.each([
    ['opaque', false],
    ['chat-blur', true],
  ] as const)('the %s variant dissolves into the content below: %s', (variant, dissolves) => {
    renderRow({ variant })
    const dissolve = screen.queryByTestId('edge-dissolve')
    expect(dissolve !== null).toBe(dissolves)
    if (dissolve) expect(dissolve).toHaveAttribute('data-edge', 'top')
    expect(screen.getByText('content')).toBeInTheDocument()
  })
})
