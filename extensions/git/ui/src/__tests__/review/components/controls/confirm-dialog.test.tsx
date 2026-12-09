import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ConfirmDialog } from '@/review/components/controls/confirm-dialog'

function renderDialog() {
  const onConfirm = vi.fn()
  const onCancel = vi.fn()
  render(
    <ConfirmDialog
      title="Delete this thread?"
      description="This cannot be undone."
      confirmLabel="Delete"
      onConfirm={onConfirm}
      onCancel={onCancel}
    />,
  )
  return { onConfirm, onCancel }
}

describe('ConfirmDialog', () => {
  it('is an alert dialog named and described by its texts', () => {
    renderDialog()

    const dialog = screen.getByRole('alertdialog', {
      name: 'Delete this thread?',
      description: 'This cannot be undone.',
    })

    expect(dialog).toBeTruthy()
  })

  it.each([
    {
      action: () => fireEvent.click(screen.getByRole('button', { name: 'Delete' })),
      reported: 'onConfirm',
    },
    {
      action: () => fireEvent.click(screen.getByRole('button', { name: 'Cancel' })),
      reported: 'onCancel',
    },
    {
      action: () => fireEvent.keyDown(screen.getByRole('alertdialog'), { key: 'Escape' }),
      reported: 'onCancel',
    },
  ] as const)('reports $reported', ({ action, reported }) => {
    const handlers = renderDialog()

    action()

    expect(handlers[reported]).toHaveBeenCalledTimes(1)
  })
})
