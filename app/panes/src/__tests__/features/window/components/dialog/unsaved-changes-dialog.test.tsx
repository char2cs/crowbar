import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import UnsavedChangesDialog from '@/features/window/components/dialog/unsaved-changes-dialog'

describe('UnsavedChangesDialog', () => {
  it.each([
    ['names the file when given', 'app.ts', 'app.ts'],
    ['falls back to a generic sentence', undefined, 'This file has unsaved changes.'],
  ])('%s', (_name, fileName, expected) => {
    render(<UnsavedChangesDialog fileName={fileName} />)
    expect(screen.getByText(expected, { exact: false })).toBeTruthy()
  })

  it.each([
    ['Cancel', 'onCancel'],
    ['Discard', 'onDiscard'],
    ['Save', 'onSave'],
  ] as const)('%s button calls %s', (label, handlerName) => {
    const handlers = { onCancel: vi.fn(), onDiscard: vi.fn(), onSave: vi.fn() }
    render(<UnsavedChangesDialog {...handlers} />)
    fireEvent.click(screen.getByRole('button', { name: label }))
    expect(handlers[handlerName]).toHaveBeenCalledOnce()
  })
})
