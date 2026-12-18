import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FilePropertiesDialog } from '@/features/file-explorer/components/dialog/file-properties-dialog'

describe('FilePropertiesDialog', () => {
  it('shows the file name, path and type, and closes on request', () => {
    const onClose = vi.fn()
    render(
      <FilePropertiesDialog
        properties={{ fileName: 'main.go', path: 'api/main.go', type: 'go' }}
        onClose={onClose}
      />,
    )

    expect(screen.getByText('main.go')).toBeTruthy()
    expect(screen.getByText('api/main.go')).toBeTruthy()
    expect(screen.getByText('go')).toBeTruthy()
    fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' })
    expect(onClose).toHaveBeenCalled()
  })
})
