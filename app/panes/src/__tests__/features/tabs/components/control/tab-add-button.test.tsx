import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import TabAddButton from '@/features/tabs/components/control/tab-add-button'

describe('TabAddButton', () => {
  it('opens a New Tab directly, with no menu in between', async () => {
    const user = userEvent.setup()
    const onNewTab = vi.fn()
    render(<TabAddButton isBottomPane={false} onNewTab={onNewTab} />)

    await user.click(screen.getByRole('button', { name: 'New tab' }))

    expect(onNewTab).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('menu')).toBeNull()
    expect(screen.queryByRole('menuitem')).toBeNull()
  })

  it.each([
    [false, true],
    [true, false],
  ])('with isBottomPane=%s the + button is present: %s', (isBottomPane, present) => {
    render(<TabAddButton isBottomPane={isBottomPane} onNewTab={vi.fn()} />)
    expect(screen.queryByRole('button', { name: 'New tab' }) !== null).toBe(present)
  })
})
