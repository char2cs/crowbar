import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AppDialog } from '@/components/ui/dialog-host/app-dialog'

describe('AppDialog', () => {
  it.each([
    ['title', { title: 'Settings' }, 'Settings'],
    ['footer', { footer: <button>Save</button> }, 'Save'],
    ['header actions', { title: 'x', headerActions: <button>Help</button> }, 'Help'],
  ])('renders the %s', (_name, props, text) => {
    render(
      <AppDialog {...props}>
        <p>body</p>
      </AppDialog>,
    )

    expect(screen.getByText('body')).toBeInTheDocument()
    expect(screen.getByText(text)).toBeInTheDocument()
  })

  it('closes through its close button', () => {
    const onClose = vi.fn()
    render(
      <AppDialog title="Settings" onClose={onClose}>
        body
      </AppDialog>,
    )

    fireEvent.click(screen.getByRole('button', { name: /close/i }))

    expect(onClose).toHaveBeenCalled()
  })
})
