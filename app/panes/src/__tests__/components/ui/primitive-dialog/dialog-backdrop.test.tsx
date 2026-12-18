import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogBackdrop } from '@/components/ui/primitive-dialog/dialog-backdrop'

describe('DialogBackdrop', () => {
  it.each(['one', 'two'])('renders its children (%s) tagged with its slot', (text) => {
    const { getByText } = render(
      <Dialog open>
        <DialogBackdrop>{text}</DialogBackdrop>
      </Dialog>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'dialog-backdrop')
  })
})
