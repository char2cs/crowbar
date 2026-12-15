import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { FileExplorerEntryRow } from '@/features/file-explorer/file-explorer/components/file-explorer-entry-row'
import { useFileClipboardStore } from '@/features/file-explorer/stores/file-explorer-clipboard-store'
import type { FileEntry } from '@/features/file-system/types/app'

const geometry = { depth: 1, indentSize: 14, height: 24, guides: null }
const file: FileEntry = { name: 'index.ts', path: '/r/index.ts', isDir: false }

const idle = { expanded: false, active: false, searchMatch: false }

const baseProps = {
  file,
  geometry,
  rowState: idle,
  dragOverPath: null,
  isDragging: false,
}

afterEach(() => useFileClipboardStore.setState({ clipboard: null }))

describe('FileExplorerEntryRow', () => {
  it('exposes selection, depth and the delegated-handler path', () => {
    render(
      <FileExplorerEntryRow {...baseProps} rowState={{ ...idle, active: true }} rowId="row-1" />,
    )
    const row = screen.getByRole('treeitem')
    expect(row).toHaveAttribute('aria-selected', 'true')
    expect(row).toHaveAttribute('aria-level', '2')
    expect(row).toHaveAttribute('id', 'row-1')
    expect(row).toHaveAttribute('data-file-path', '/r/index.ts')
  })

  it.each([
    { name: 'a closed folder', isExpanded: false, expanded: 'false' },
    { name: 'an expanded folder', isExpanded: true, expanded: 'true' },
  ])('reports $name through aria-expanded', ({ isExpanded, expanded }) => {
    render(
      <FileExplorerEntryRow
        {...baseProps}
        file={{ name: 'src', path: '/r/src', isDir: true }}
        rowState={{ ...idle, expanded: isExpanded }}
      />,
    )
    expect(screen.getByRole('treeitem')).toHaveAttribute('aria-expanded', expanded)
  })

  it.each([
    { feedback: 'copied-path', text: '✓ path copied' },
    { feedback: 'copied-rel', text: '✓ rel copied' },
    { feedback: 'created', text: '✓ created' },
    { feedback: 'err', text: '✕ failed' },
  ] as const)('shows $text for $feedback feedback', ({ feedback, text }) => {
    render(<FileExplorerEntryRow {...baseProps} fileFeedback={new Map([[file.path, feedback]])} />)
    expect(screen.getByRole('treeitem')).toHaveTextContent(text)
  })

  it('marks the part of the name a search matched', () => {
    render(
      <FileExplorerEntryRow
        {...baseProps}
        searchQuery="dex"
        rowState={{ ...idle, searchMatch: true }}
      />,
    )
    expect(screen.getByText('dex').tagName).toBe('MARK')
  })

  it('shows a displayName in place of the entry name', () => {
    render(<FileExplorerEntryRow {...baseProps} displayName="a/b" />)
    expect(screen.getByRole('treeitem')).toHaveTextContent('a/b')
  })

  it('draws an entry cut to the clipboard differently from a plain one', () => {
    const { rerender } = render(<FileExplorerEntryRow {...baseProps} />)
    const plain = screen.getByRole('treeitem').className
    useFileClipboardStore.setState({
      clipboard: { entries: [{ path: file.path, is_dir: false }], operation: 'cut', wsId: 'ws' },
    })
    rerender(<FileExplorerEntryRow {...baseProps} />)
    expect(screen.getByRole('treeitem').className).not.toBe(plain)
  })
})
