import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPopover } from '@/components/ui/emoji/emoji-popover'

type Visibility = 'open' | 'closed'

const renderPopover = (visibility: Visibility, setIsOpen = vi.fn()) =>
  render(
    <EmojiPopover
      isOpen={visibility === 'open'}
      setIsOpen={setIsOpen}
      control={<button>Pick</button>}
    >
      <div>picker body</div>
    </EmojiPopover>,
  )

describe('EmojiPopover', () => {
  it.each<[Visibility, boolean]>([
    ['open', true],
    ['closed', false],
  ])('when %s shows the picker: %s', (visibility, shown) => {
    renderPopover(visibility)

    expect(screen.queryByText('picker body') !== null).toBe(shown)
    expect(screen.getByRole('button', { name: 'Pick' })).toBeInTheDocument()
  })

  it('asks to open when the control is clicked', async () => {
    const setIsOpen = vi.fn()
    renderPopover('closed', setIsOpen)

    await userEvent.setup().click(screen.getByRole('button', { name: 'Pick' }))

    expect(setIsOpen).toHaveBeenCalledWith(true, expect.anything())
  })
})
