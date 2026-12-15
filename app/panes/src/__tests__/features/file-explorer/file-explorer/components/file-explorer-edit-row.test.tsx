import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileExplorerEditRow } from '@/features/file-explorer/file-explorer/components/file-explorer-edit-row'
import type { FileEntry } from '@/features/file-system/types/app'

const geometry = { depth: 0, indentSize: 14, height: 24, guides: null }

function renderRow(file: FileEntry) {
  const handlers = {
    onEditingValueChange: vi.fn(),
    onKeyDown: vi.fn(),
    onBlur: vi.fn(),
  }
  render(<FileExplorerEditRow file={file} geometry={geometry} editingValue="draft" {...handlers} />)
  return handlers
}

describe('FileExplorerEditRow', () => {
  it.each([
    { kind: 'file', file: { name: '', path: '/r/new', isEditing: true }, placeholder: 'file name' },
    {
      kind: 'folder',
      file: { name: '', path: '/r/new', isDir: true, isEditing: true },
      placeholder: 'folder name',
    },
  ])('asks for a $kind name', ({ file, placeholder }) => {
    renderRow(file)
    expect(screen.getByPlaceholderText(placeholder)).toHaveValue('draft')
  })

  it('takes focus when it appears', () => {
    renderRow({ name: '', path: '/r/new', isEditing: true })
    expect(screen.getByPlaceholderText('file name')).toHaveFocus()
  })

  it('reports typing, keys and blur with the entry', () => {
    const file = { name: '', path: '/r/new', isEditing: true }
    const handlers = renderRow(file)
    const input = screen.getByPlaceholderText('file name')
    fireEvent.change(input, { target: { value: 'a.ts' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    fireEvent.blur(input)
    expect(handlers.onEditingValueChange).toHaveBeenCalledWith('a.ts')
    expect(handlers.onKeyDown).toHaveBeenCalledWith(expect.anything(), file)
    expect(handlers.onBlur).toHaveBeenCalledWith(file)
  })

  it('starts a rename from the current name', () => {
    const handlers = renderRow({ name: 'old.ts', path: '/r/old.ts', isRenaming: true })
    handlers.onEditingValueChange.mockClear()
    const input = screen.getByPlaceholderText('file name')
    fireEvent.blur(input)
    fireEvent.focus(input)
    expect(handlers.onEditingValueChange).toHaveBeenCalledWith('old.ts')
  })
})
