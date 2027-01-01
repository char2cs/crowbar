import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ThreadFooter } from '@/review/thread/item/thread-footer'

type FooterState = 'open' | 'resolved'

function renderFooter(state: FooterState) {
  const handlers = {
    onReply: vi.fn().mockResolvedValue(undefined),
    onResolve: vi.fn().mockResolvedValue(undefined),
    onReopen: vi.fn().mockResolvedValue(undefined),
  }
  render(<ThreadFooter isResolved={state === 'resolved'} hasHeader={false} {...handlers} />)
  return handlers
}

describe('ThreadFooter', () => {
  it.each([
    { state: 'open', button: 'Resolve', handler: 'onResolve', replyBox: true },
    { state: 'resolved', button: 'Reopen', handler: 'onReopen', replyBox: false },
  ] as const)(
    '$button on a $state thread calls $handler',
    async ({ state, button, handler, replyBox }) => {
      const handlers = renderFooter(state)

      fireEvent.click(screen.getByRole('button', { name: button }))

      await waitFor(() => expect(handlers[handler]).toHaveBeenCalledTimes(1))
      expect(screen.queryByRole('textbox', { name: 'Reply' }) !== null).toBe(replyBox)
    },
  )

  it('opens a composer on the reply box and closes it after replying', async () => {
    const { onReply } = renderFooter('open')

    fireEvent.click(screen.getByRole('textbox', { name: 'Reply' }))
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'thanks' } })
    fireEvent.click(screen.getByRole('button', { name: 'Reply' }))

    await waitFor(() => expect(onReply).toHaveBeenCalledWith('thanks'))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Resolve' })).toBeTruthy())
  })

  it('opens a composer on a tap beside the reply box', () => {
    renderFooter('open')
    const { parentElement } = screen.getByRole('textbox', { name: 'Reply' })

    fireEvent.click(parentElement as HTMLElement)

    expect(screen.getByRole('button', { name: 'Reply' })).toBeTruthy()
  })
})
