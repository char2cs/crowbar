import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'

describe('DialogContent', () => {
  it.each([
    [true, 1],
    [false, 0],
  ])('showCloseButton=%s renders %i close button(s)', (showCloseButton, count) => {
    render(
      <Dialog open>
        <DialogContent showCloseButton={showCloseButton}>body</DialogContent>
      </Dialog>,
    )

    expect(screen.getByRole('dialog')).toHaveTextContent('body')
    expect(screen.queryAllByRole('button', { name: 'Close' })).toHaveLength(count)
  })

  it('asks to close when the close button is pressed', () => {
    const onOpenChange = vi.fn()
    render(
      <Dialog open onOpenChange={onOpenChange}>
        <DialogContent>body</DialogContent>
      </Dialog>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Close' }))

    expect(onOpenChange).toHaveBeenCalledWith(false, expect.anything())
  })
})
