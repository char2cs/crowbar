import type { ReactElement } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { PaneBoundary } from '@/features/panes/components/frame/pane-boundary'

let shouldThrow = true

function Exploding() {
  if (shouldThrow) throw new Error('surface exploded')
  return <div data-testid="healthy" />
}

const boundary = (paneId: string) => (
  <PaneBoundary paneId={paneId}>
    <Exploding />
  </PaneBoundary>
)

function silenceReactErrorLog() {
  const log = vi.spyOn(console, 'error').mockImplementation(() => {})
  return () => log.mockRestore()
}

afterEach(() => {
  cleanup()
  shouldThrow = true
})

describe('PaneBoundary', () => {
  it('renders its children while they behave', () => {
    shouldThrow = false
    render(
      <PaneBoundary paneId="p1">
        <Exploding />
      </PaneBoundary>,
    )
    expect(screen.getByTestId('healthy')).toBeInTheDocument()
  })

  it('shows the error and a retry instead of a crashed pane', () => {
    const restore = silenceReactErrorLog()
    render(
      <PaneBoundary paneId="p1">
        <Exploding />
      </PaneBoundary>,
    )
    restore()
    expect(screen.getByText('This pane encountered an error')).toBeInTheDocument()
    expect(screen.getByText('surface exploded')).toBeInTheDocument()
  })

  it.each([
    ['Retry is pressed', () => fireEvent.click(screen.getByRole('button', { name: 'Retry' }))],
    [
      'the boundary is pointed at another pane',
      (rerender: (ui: ReactElement) => void) => rerender(boundary('p2')),
    ],
  ])('recovers once %s and the children behave again', (_, recover) => {
    const restore = silenceReactErrorLog()
    const { rerender } = render(boundary('p1'))
    restore()
    shouldThrow = false

    recover(rerender)

    expect(screen.getByTestId('healthy')).toBeInTheDocument()
  })
})
