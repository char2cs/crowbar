import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'

describe('DialogTitle', () => {
  it.each(['one', 'two'])('renders its children (%s) tagged with its slot', (text) => {
    const { getByText } = render(
      <Dialog open>
        <DialogTitle>{text}</DialogTitle>
      </Dialog>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'dialog-title')
  })
})
