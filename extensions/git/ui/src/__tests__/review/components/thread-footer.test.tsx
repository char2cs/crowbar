import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ThreadFooter } from '@/review/components/thread-footer'

function renderFooter(isResolved: boolean) {
  const handlers = {
    onReply: vi.fn().mockResolvedValue(undefined),
    onResolve: vi.fn().mockResolvedValue(undefined),
    onReopen: vi.fn().mockResolvedValue(undefined),
  }
  render(<ThreadFooter isResolved={isResolved} hasHeader={false} {...handlers} />)
  return handlers
}

describe('ThreadFooter', () => {
  it('lets an open thread be replied to and resolved', async () => {
    const { onResolve } = renderFooter(false)

    fireEvent.click(screen.getByRole('button', { name: 'Resolve' }))

    await waitFor(() => expect(onResolve).toHaveBeenCalledTimes(1))
    expect(screen.getByRole('textbox', { name: 'Reply' })).toBeTruthy()
  })

  it('lets a resolved thread be reopened and no longer offers a reply', async () => {
    const { onReopen } = renderFooter(true)

    fireEvent.click(screen.getByRole('button', { name: 'Reopen' }))

    await waitFor(() => expect(onReopen).toHaveBeenCalledTimes(1))
    expect(screen.queryByRole('textbox', { name: 'Reply' })).toBeNull()
  })

  it('opens a composer on the reply box and closes it after replying', async () => {
    const { onReply } = renderFooter(false)

    fireEvent.click(screen.getByRole('textbox', { name: 'Reply' }))
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'thanks' } })
    fireEvent.click(screen.getByRole('button', { name: 'Reply' }))

    await waitFor(() => expect(onReply).toHaveBeenCalledWith('thanks'))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Resolve' })).toBeTruthy())
  })
})
