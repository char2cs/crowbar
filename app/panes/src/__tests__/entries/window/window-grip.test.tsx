import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { windowHeader } from '@/entries/window/follow-window-header'
import { WindowGrip } from '@/entries/window/window-grip'
import type { WindowHeader } from '@/sdk/layout/window-header'

beforeEach(() => windowHeader.setState(windowHeader.getInitialState(), true))

function renderGrip(header: WindowHeader) {
  windowHeader.setState(header, true)
  const controls = { moveWindow: vi.fn(), closeWindow: vi.fn() }
  render(<WindowGrip controls={controls} />)
  return controls
}

describe('WindowGrip', () => {
  it('covers the header room and moves the window, with no close button of its own', () => {
    const controls = renderGrip({ inset: 44, height: 42, close: false })
    const grip = screen.getByTestId('window-grip')
    expect(grip).toHaveStyle({ height: '42px' })
    fireEvent.mouseDown(grip, { button: 0 })
    expect(controls.moveWindow).toHaveBeenCalledOnce()
    expect(screen.queryByRole('button', { name: 'Close window' })).not.toBeInTheDocument()
  })

  it('takes hold of the window once the shell gives it room', () => {
    const controls = renderGrip({ inset: 44, height: 0, close: true })
    expect(screen.queryByTestId('window-grip')).not.toBeInTheDocument()
    act(() => windowHeader.setState({ inset: 44, height: 42, close: true }))
    fireEvent.mouseDown(screen.getByTestId('window-grip'), { button: 0 })
    expect(controls.moveWindow).toHaveBeenCalledOnce()
    expect(screen.getByRole('button', { name: 'Close window' })).toBeInTheDocument()
  })
})
