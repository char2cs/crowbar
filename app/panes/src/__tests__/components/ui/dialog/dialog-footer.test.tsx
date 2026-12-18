import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogFooter } from '@/components/ui/dialog/dialog-footer'

describe('DialogFooter', () => {
  it.each(['one', 'two'])('renders its children (%s) tagged with its slot', (text) => {
    const { getByText } = render(
      <Dialog open>
        <DialogFooter>{text}</DialogFooter>
      </Dialog>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'dialog-footer')
  })
})
