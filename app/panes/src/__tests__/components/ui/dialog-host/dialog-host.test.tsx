import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { DialogHost } from '@/components/ui/dialog-host/dialog-host'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

const confirmRequest = (overrides: Partial<DialogRequest> = {}) =>
  ({
    id: 1,
    kind: 'confirm' as const,
    title: 'Delete file',
    message: 'This cannot be undone',
    confirmLabel: 'Delete',
    cancelLabel: 'Keep',
    destructive: false,
    onConfirm: vi.fn(),
    onDismiss: vi.fn(),
    ...overrides,
  }) as Extract<DialogRequest, { kind: 'confirm' }>

const promptRequest = () => ({
  id: 2,
  kind: 'prompt' as const,
  title: 'Rename',
  message: 'New name',
  confirmLabel: 'Save',
  cancelLabel: 'Cancel',
  defaultValue: 'old',
  placeholder: 'name here',
  onConfirm: vi.fn(),
  onDismiss: vi.fn(),
})

describe('DialogHost confirm', () => {
  it('shows the title, message and both labels', () => {
    render(<DialogHost request={confirmRequest()} onSettled={vi.fn()} />)

    expect(screen.getByText('Delete file')).toBeInTheDocument()
    expect(screen.getByText('This cannot be undone')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Delete' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Keep' })).toBeInTheDocument()
  })

  it('confirms once and reports it settled', () => {
    const request = confirmRequest()
    const onSettled = vi.fn()
    render(<DialogHost request={request} onSettled={onSettled} />)

    fireEvent.click(screen.getByRole('button', { name: 'Delete' }))
    fireEvent.click(screen.getByRole('button', { name: 'Delete' }))

    expect(request.onConfirm).toHaveBeenCalledOnce()
    expect(request.onDismiss).not.toHaveBeenCalled()
    expect(onSettled).toHaveBeenCalledOnce()
  })

  it.each([
    ['the cancel button', () => fireEvent.click(screen.getByRole('button', { name: 'Keep' }))],
    ['Escape', () => fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' })],
  ])('dismisses through %s without confirming', (_name, dismiss) => {
    const request = confirmRequest()
    const onSettled = vi.fn()
    render(<DialogHost request={request} onSettled={onSettled} />)

    dismiss()

    expect(request.onDismiss).toHaveBeenCalledOnce()
    expect(request.onConfirm).not.toHaveBeenCalled()
    expect(onSettled).toHaveBeenCalledOnce()
  })

  it('puts focus on the cancel button first', async () => {
    render(<DialogHost request={confirmRequest()} onSettled={vi.fn()} />)

    await waitFor(() => expect(screen.getByRole('button', { name: 'Keep' })).toHaveFocus())
  })
})

describe('DialogHost prompt', () => {
  it('starts with the default value and the placeholder', () => {
    render(<DialogHost request={promptRequest()} onSettled={vi.fn()} />)

    expect(screen.getByRole('textbox')).toHaveValue('old')
    expect(screen.getByPlaceholderText('name here')).toBeInTheDocument()
  })

  it('confirms with the typed value', () => {
    const request = promptRequest()
    render(<DialogHost request={request} onSettled={vi.fn()} />)

    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'fresh' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(request.onConfirm).toHaveBeenCalledExactlyOnceWith('fresh')
  })

  it('confirms when the form is submitted', () => {
    const request = promptRequest()
    render(<DialogHost request={request} onSettled={vi.fn()} />)

    fireEvent.submit(screen.getByRole('textbox').closest('form') as HTMLFormElement)

    expect(request.onConfirm).toHaveBeenCalledExactlyOnceWith('old')
  })
})

it('takes a prompted name literally', () => {
  render(<DialogHost request={promptRequest()} onSettled={vi.fn()} />)
  expectLiteralText(screen.getByRole('textbox'))
})
