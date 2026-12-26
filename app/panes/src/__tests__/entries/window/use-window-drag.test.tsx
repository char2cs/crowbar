import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useWindowDrag } from '@/entries/window/use-window-drag'
import type { PaneClient } from '@/sdk/pane/pane-client'

function TitleBar({ controls }: { controls?: Pick<PaneClient, 'moveWindow'> }) {
  const drag = useWindowDrag(controls)
  return (
    <div ref={drag} data-testid="bar">
      <div className="names" data-testid="names">
        <span>Title</span>
      </div>
      <button>Act</button>
    </div>
  )
}

const bar = () => screen.getByTestId('bar')

describe('useWindowDrag', () => {
  it.each([
    ['moves the window from the bare bar', bar, 0, 1],
    ['moves the window from the ground around the names', () => screen.getByTestId('names'), 0, 1],
    ['leaves a press on a name alone', () => screen.getByText('Title'), 0, 0],
    ['leaves a press on a control alone', () => screen.getByRole('button'), 0, 0],
    ['leaves a secondary press alone', bar, 2, 0],
  ])('%s', (_name, target, button, moves) => {
    const moveWindow = vi.fn()
    render(<TitleBar controls={{ moveWindow }} />)
    fireEvent.mouseDown(target(), { button })
    expect(moveWindow).toHaveBeenCalledTimes(moves)
  })

  it('stops moving the window once it is no longer given the controls', () => {
    const moveWindow = vi.fn()
    const view = render(<TitleBar controls={{ moveWindow }} />)
    view.rerender(<TitleBar />)
    fireEvent.mouseDown(bar(), { button: 0 })
    expect(moveWindow).not.toHaveBeenCalled()
  })
})
