import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPopover } from '@/components/ui/emoji-popover'

const renderPopover = (isOpen: boolean, setIsOpen = vi.fn()) =>
  render(
    <EmojiPopover isOpen={isOpen} setIsOpen={setIsOpen} control={<button>Pick</button>}>
      <div>picker body</div>
    </EmojiPopover>,
  )

describe('EmojiPopover', () => {
  it.each([
    [true, true],
    [false, false],
  ])('with isOpen=%s shows the picker: %s', (isOpen, shown) => {
    renderPopover(isOpen)

    expect(screen.queryByText('picker body') !== null).toBe(shown)
    expect(screen.getByRole('button', { name: 'Pick' })).toBeInTheDocument()
  })

  it('asks to open when the control is clicked', async () => {
    const setIsOpen = vi.fn()
    renderPopover(false, setIsOpen)

    await userEvent.setup().click(screen.getByRole('button', { name: 'Pick' }))

    expect(setIsOpen).toHaveBeenCalledWith(true, expect.anything())
  })
})
