import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/components/layout/sidebar-panel/sidebar-files-panel', () => ({
  SidebarFilesPanel: ({ onFileOpened }: { onFileOpened: () => void }) => (
    <button onClick={onFileOpened}>open a file</button>
  ),
}))

import { FilesScreen } from '@/components/layout/browser/files-screen'

describe('FilesScreen', () => {
  it('shows the files panel as a labelled region and reports an opened file', () => {
    const onFileOpened = vi.fn()
    render(<FilesScreen onFileOpened={onFileOpened} />)

    expect(screen.getByRole('region', { name: 'Files' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'open a file' }))
    expect(onFileOpened).toHaveBeenCalledOnce()
  })
})
