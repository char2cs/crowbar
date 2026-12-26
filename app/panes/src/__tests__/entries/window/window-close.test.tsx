import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { WindowClose } from '@/entries/window/window-close'

describe('WindowClose', () => {
  it('closes its window', async () => {
    const closeWindow = vi.fn()
    render(<WindowClose controls={{ closeWindow }} />)
    await userEvent.click(screen.getByRole('button', { name: 'Close window' }))
    expect(closeWindow).toHaveBeenCalledOnce()
  })
})
