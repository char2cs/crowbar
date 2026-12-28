import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'

type Props = Parameters<typeof ComposerActionButton>[0]

function draw(props: Partial<Props>) {
  const onSend = vi.fn()
  const onStop = vi.fn()
  render(
    <ComposerActionButton
      hasText={false}
      working={false}
      canStop={false}
      sending={false}
      onSend={onSend}
      onStop={onStop}
      {...props}
    />,
  )
  return { onSend, onStop }
}

describe('ComposerActionButton', () => {
  it.each([
    ['idle', {}, 'Send prompt', true],
    ['idle with a custom label', { idleLabel: 'Start' }, 'Start', true],
    ['typed text', { hasText: true }, 'Send prompt', false],
    [
      'typed text while the turn works',
      { hasText: true, working: true },
      'Queue this message',
      false,
    ],
    [
      'typed text while a turn that takes messages works',
      { hasText: true, working: true, takesMidTurn: true },
      'Send prompt',
      false,
    ],
    [
      'typed text while sending a stoppable turn',
      { hasText: true, sending: true, canStop: true },
      'Queue this message',
      false,
    ],
    [
      'typed text while sending an unstoppable turn',
      { hasText: true, sending: true },
      'Send prompt',
      false,
    ],
    [
      'an empty field on a stoppable turn',
      { working: true, canStop: true },
      'Stop this turn',
      false,
    ],
    ['sending an empty field', { sending: true }, 'Sending', true],
    ['an empty field on an unstoppable turn', { working: true }, 'Send prompt', true],
  ])('%s is labelled "%s" and disabled=%s', (_, props, label, disabled) => {
    draw(props)

    expect(screen.getByRole('button', { name: label }).hasAttribute('disabled')).toBe(disabled)
  })

  it('blocks a send with text', async () => {
    const { onSend } = draw({ hasText: true, sendBlockedReason: 'Offline' })
    const button = screen.getByRole('button', { name: 'Send prompt' })

    expect(button).toBeDisabled()
    await userEvent.setup().click(button)
    expect(onSend).not.toHaveBeenCalled()
  })

  it('ignores a block reason while there is no text', () => {
    draw({ working: true, canStop: true, sendBlockedReason: 'Offline' })

    expect(screen.getByRole('button', { name: 'Stop this turn' })).toBeEnabled()
  })

  it.each<[string, Partial<Props>, 'onSend' | 'onStop']>([
    ['sends with text', { hasText: true }, 'onSend'],
    ['queues with text on a working turn', { hasText: true, working: true }, 'onSend'],
    ['stops an empty stoppable turn', { working: true, canStop: true }, 'onStop'],
  ])('%s through %s', async (_, props, handler) => {
    const calls = draw(props)

    await userEvent.setup().click(screen.getByRole('button'))

    expect(calls[handler]).toHaveBeenCalledTimes(1)
  })

  it('keeps focus in the editor when pressed', () => {
    draw({ hasText: true })
    const press = new MouseEvent('mousedown', { bubbles: true, cancelable: true })

    screen.getByRole('button').dispatchEvent(press)

    expect(press.defaultPrevented).toBe(true)
  })
})
