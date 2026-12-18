import { fireEvent, render, screen } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { TabCloseButton } from '@/features/tabs/components/control/tab-close-button'

describe('TabCloseButton', () => {
  it.each([
    ['closes an unpinned tab', false, 'close', 'unpin'],
    ['unpins a pinned tab', true, 'unpin', 'close'],
  ])('%s', (_name, isPinned, called, untouched) => {
    const handlers = { close: vi.fn(), unpin: vi.fn() }
    render(
      <TabCloseButton
        bufferId="b1"
        isPinned={isPinned}
        isActive
        onClose={handlers.close}
        onUnpin={handlers.unpin}
      />,
    )
    fireEvent.click(screen.getByRole('button'))
    expect(handlers[called as 'close' | 'unpin']).toHaveBeenCalledWith('b1')
    expect(handlers[untouched as 'close' | 'unpin']).not.toHaveBeenCalled()
  })
})
