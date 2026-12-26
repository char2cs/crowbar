import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Dialog, DialogPortal } from '@/components/ui/dialog/dialog'
import { DialogViewport } from '@/components/ui/primitive-dialog/dialog-viewport'

describe('DialogViewport', () => {
  it.each(['one', 'two'])('renders its children (%s) tagged with its slot', (text) => {
    const { getByText } = render(
      <Dialog open>
        <DialogPortal>
          <DialogViewport>{text}</DialogViewport>
        </DialogPortal>
      </Dialog>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'dialog-viewport')
  })
})
