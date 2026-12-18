import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogDescription } from '@/components/ui/dialog/dialog-description'

describe('DialogDescription', () => {
  it.each(['one', 'two'])('renders its children (%s) tagged with its slot', (text) => {
    const { getByText } = render(
      <Dialog open>
        <DialogDescription>{text}</DialogDescription>
      </Dialog>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'dialog-description')
  })
})
