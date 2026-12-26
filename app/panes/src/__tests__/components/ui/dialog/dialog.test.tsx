import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'

function backdrops() {
  return document.querySelectorAll('[data-slot="dialog-backdrop"]')
}

describe('Dialog backdrop', () => {
  it('renders a backdrop for an open dialog', async () => {
    render(
      <Dialog open>
        <DialogContent>
          <DialogTitle>Outer</DialogTitle>
        </DialogContent>
      </Dialog>,
    )

    await screen.findByRole('dialog', { name: 'Outer' })

    expect(backdrops()).toHaveLength(1)
  })

  it('renders its own backdrop for a dialog opened inside another dialog', async () => {
    render(
      <Dialog open>
        <DialogContent>
          <DialogTitle>Outer</DialogTitle>
          <Dialog open>
            <DialogContent>
              <DialogTitle>Inner</DialogTitle>
            </DialogContent>
          </Dialog>
        </DialogContent>
      </Dialog>,
    )

    await screen.findByRole('dialog', { name: 'Inner', hidden: true })

    expect(backdrops()).toHaveLength(2)
  })
})
