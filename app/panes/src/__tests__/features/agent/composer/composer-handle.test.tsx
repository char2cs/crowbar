import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ComposerHandle } from '@/features/agent/composer/composer-handle'

function draw(overrides: Partial<Parameters<typeof ComposerHandle>[0]> = {}) {
  const onSend = vi.fn()
  const onStop = vi.fn()
  const view = render(
    <ComposerHandle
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
    expect(queue.className).toMatch(/\bqueue\b/)
    expect(queue.className).not.toMatch(/\bhalt\b/)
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
    expect(button.className).not.toMatch(/\boff\b/)
    fireEvent.click(button)
    expect(onSend).toHaveBeenCalled()
  })

  it.each([
    {
      name: 'sends text mid-delivery when there is no running turn to stop',
      props: { hasText: true, sending: true },
      label: 'Send prompt',
      enabled: true,
    },
    {
      name: 'stays inert when working but nothing can stop it',
      props: { working: true, canStop: false },
      label: 'Send prompt',
      enabled: false,
    },
    {
      name: 'prefers the stop control over the sending spinner',
      props: { working: true, canStop: true, sending: true },
      label: 'Stop this turn',
      enabled: true,
    },
  ])('$name', ({ props, label, enabled }) => {
    draw(props)

    const button = screen.getByRole<HTMLButtonElement>('button', { name: label })
    expect(button.disabled).toBe(!enabled)
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('goes inert with nothing to send and no turn in flight', () => {
    const { onSend, onStop } = draw()

    const button = screen.getByRole('button', { name: 'Send prompt' })
    expect(button).toBeDisabled()
    expect(button.className).toMatch(/\boff\b/)
    fireEvent.click(button)
    expect(onSend).not.toHaveBeenCalled()
    expect(onStop).not.toHaveBeenCalled()
  })

  it('becomes the stop control with an empty box and a stoppable turn running', () => {
    const { onStop } = draw({ working: true, canStop: true })

    const button = screen.getByRole('button', { name: 'Stop this turn' })
    expect(button).toBeEnabled()
    expect(button.className).toMatch(/\bhalt\b/)
    fireEvent.click(button)
    expect(onStop).toHaveBeenCalled()
  })

  it('shows a sending spinner once a prompt is dispatched but not yet proven delivered', () => {
    const { container, onSend, onStop } = draw({ sending: true })

    const button = screen.getByRole('button', { name: 'Sending' })
    expect(button).toBeDisabled()
    expect(button.className).toMatch(/\boff\b/)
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

  it('renders send and plus as siblings, plus first in DOM order', () => {
    draw()

    const send = screen.getByRole('button', { name: 'Send prompt' })
    const plus = screen.getByRole('button', { name: /add to this message/i })
    expect(plus.compareDocumentPosition(send) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})
