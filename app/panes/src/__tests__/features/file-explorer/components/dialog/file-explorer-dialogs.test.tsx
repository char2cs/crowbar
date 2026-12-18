import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileExplorerDialogs } from '@/features/file-explorer/components/dialog/file-explorer-dialogs'

function renderDialogs(overrides: Partial<Parameters<typeof FileExplorerDialogs>[0]> = {}) {
  const props = {
    alertDialog: null,
    onCloseAlertDialog: vi.fn(),
    openAllFilesDialog: null,
    isOpeningAllFiles: false,
    onCloseOpenAllFilesDialog: vi.fn(),
    onConfirmOpenAllFiles: vi.fn(),
    deleteCandidate: null,
    isDeletingPath: false,
    onCloseDeleteDialog: vi.fn(),
    onConfirmDelete: vi.fn(),
    getPathBaseName: (path: string) => path.split('/').pop() ?? path,
    ...overrides,
  }
  render(<FileExplorerDialogs {...props} />)
  return props
}

describe('FileExplorerDialogs', () => {
  it('renders nothing while no dialog is requested', () => {
    renderDialogs()

    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('shows an alert and closes it with OK', () => {
    const props = renderDialogs({ alertDialog: { title: 'Oops', message: 'It broke' } })

    expect(screen.getByText('It broke')).toBeTruthy()
    fireEvent.click(screen.getByText('OK'))
    expect(props.onCloseAlertDialog).toHaveBeenCalled()
  })

  it.each([
    { isOpeningAllFiles: false, label: 'Open' },
    { isOpeningAllFiles: true, label: 'Opening...' },
  ])(
    'confirms opening all files while opening is $isOpeningAllFiles',
    ({ isOpeningAllFiles, label }) => {
      const props = renderDialogs({
        openAllFilesDialog: { filePaths: ['a', 'b', 'c'] },
        isOpeningAllFiles,
      })

      expect(screen.getByText('3 files will be opened in tabs. Continue?')).toBeTruthy()
      fireEvent.click(screen.getByText(label))
      expect(props.onConfirmOpenAllFiles).toHaveBeenCalledTimes(isOpeningAllFiles ? 0 : 1)
    },
  )

  it.each([
    {
      candidate: { path: 'src/lib', isDir: true },
      title: 'Delete Folder',
      message:
        'Are you sure you want to delete the folder "lib" and all its contents? This action cannot be undone.',
    },
    {
      candidate: { path: 'src/a.ts', isDir: false },
      title: 'Delete File',
      message: 'Are you sure you want to delete the file "a.ts"? This action cannot be undone.',
    },
  ])('asks before deleting $title', ({ candidate, title, message }) => {
    const props = renderDialogs({ deleteCandidate: candidate })

    expect(screen.getByText(title)).toBeTruthy()
    expect(screen.getByText(message)).toBeTruthy()
    fireEvent.click(screen.getByText('Delete'))
    expect(props.onConfirmDelete).toHaveBeenCalled()
  })
})
