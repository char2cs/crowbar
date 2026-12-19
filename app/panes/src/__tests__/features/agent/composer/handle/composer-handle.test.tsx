import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ComposerHandle } from '@/features/agent/composer/handle/composer-handle'

function draw(overrides: Partial<Parameters<typeof ComposerHandle>[0]> = {}) {
  const onSend = vi.fn()
  const onStop = vi.fn()
  const view = render(
    <ComposerHandle
      fieldHeight={20}
      hasText={false}
      working={false}
      canStop={false}
      sending={false}
      onSend={onSend}
      onStop={onStop}
      attach={<button type="button" aria-label="Add to this message" />}
      {...overrides}
    />,
  )
  return { ...view, onSend, onStop }
}

describe('ComposerHandle', () => {
  it('queues typed text while a turn runs, and stops once the box is empty', () => {
    const typed = draw({ hasText: true, working: true, canStop: true })
    const queue = screen.getByRole('button', { name: 'Queue this message' })
    expect(queue).toBeEnabled()
    fireEvent.click(queue)
    expect(typed.onSend).toHaveBeenCalled()
    expect(typed.onStop).not.toHaveBeenCalled()
    typed.unmount()

    draw({ hasText: false, working: true, canStop: true })
    expect(screen.getByRole('button', { name: 'Stop this turn' })).toBeEnabled()
  })

  it('sends when there is text to send', () => {
    const { onSend } = draw({ hasText: true })

    const button = screen.getByRole('button', { name: 'Send prompt' })
    expect(button).toBeEnabled()
    fireEvent.click(button)
    expect(onSend).toHaveBeenCalled()
  })

  it('sends text even mid-delivery, when there is no running turn to stop', () => {
    draw({ hasText: true, sending: true })

    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeEnabled()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it.each([
    ['nothing to send and no turn in flight', {}],
    ['a turn working that nothing can stop', { working: true, canStop: false }],
  ])('goes inert with %s', (_, overrides) => {
    const { onSend, onStop } = draw(overrides)

    const button = screen.getByRole('button', { name: 'Send prompt' })
    expect(button).toBeDisabled()
    fireEvent.click(button)
    expect(onSend).not.toHaveBeenCalled()
    expect(onStop).not.toHaveBeenCalled()
  })

  it('becomes the stop control with an empty box and a stoppable turn running', () => {
    const { onStop } = draw({ working: true, canStop: true })

    const button = screen.getByRole('button', { name: 'Stop this turn' })
    expect(button).toBeEnabled()
    fireEvent.click(button)
    expect(onStop).toHaveBeenCalled()
  })

  it('shows a sending spinner once a prompt is dispatched but not yet proven delivered', () => {
    const { container, onSend, onStop } = draw({ sending: true })

    const button = screen.getByRole('button', { name: 'Sending' })
    expect(button).toBeDisabled()
    expect(container.querySelector('[data-flicker-spinner]')).toBeInTheDocument()
    fireEvent.click(button)
    expect(onSend).not.toHaveBeenCalled()
    expect(onStop).not.toHaveBeenCalled()
  })

  it('becomes the stop control while a prompt it can take back is on its way', () => {
    const { onStop } = draw({ sending: true, canStop: true })

    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))
    expect(onStop).toHaveBeenCalled()
  })

  it('prefers the stop control over the sending spinner when both apply', () => {
    draw({ working: true, canStop: true, sending: true })

    expect(screen.getByRole('button', { name: 'Stop this turn' })).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('renders send and plus as siblings, plus first in DOM order', () => {
    draw()

    const send = screen.getByRole('button', { name: 'Send prompt' })
    const plus = screen.getByRole('button', { name: /add to this message/i })
    expect(plus.compareDocumentPosition(send) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})
