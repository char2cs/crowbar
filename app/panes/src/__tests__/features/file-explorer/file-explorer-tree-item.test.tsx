import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SIDEBAR_FILE_ROW_HEIGHT } from '@/components/sidebar/lib/sidebar-file-row-height'
import { FileExplorerTreeItem } from '@/features/file-explorer/file-explorer/components/file-explorer-tree-item'
import { FILE_TREE_DENSITY_CONFIG } from '@/features/file-explorer/lib/file-tree-density'
import type { FileEntry } from '@/features/file-system/types/app'

vi.mock('@/features/file-explorer/stores/file-explorer-clipboard-store', () => ({
  useFileClipboardStore: () => false,
}))

const makeFile = (name: string, path: string, isDir = false): FileEntry => ({
  name,
  path,
  isDir,
})

const defaultProps = {
  depth: 0,
  guideTargets: [],
  previousDepth: 0,
  nextDepth: 0,
  indentSize: 14,
  rowHeight: FILE_TREE_DENSITY_CONFIG.default.rowHeight,
  isExpanded: false,
  isActive: false,
  dragOverPath: null,
  isDragging: false,
  editingValue: '',
  onEditingValueChange: vi.fn(),
  onKeyDown: vi.fn(),
  onBlur: vi.fn(),
}

describe('FileExplorerTreeItem decorations', () => {
  it('renders a file row with no status letter or tinted name', () => {
    const file = makeFile('index.ts', '/repo/index.ts')
    const { container } = render(<FileExplorerTreeItem {...defaultProps} file={file} />)
    expect(screen.getByText('index.ts')).toBeInTheDocument()
    expect(container.querySelector('[aria-label]')).toBeNull()
  })

  it('renders a folder row with no status letter', () => {
    const folder = makeFile('src', '/repo/src', true)
    const { container } = render(<FileExplorerTreeItem {...defaultProps} file={folder} />)
    expect(screen.getByText('src')).toBeInTheDocument()
    expect(container.querySelector('[aria-label]')).toBeNull()
  })
})

describe('FileExplorerTreeItem disclosure chevron', () => {
  it('reserves the chevron slot but draws no caret for a file', () => {
    const file = makeFile('index.ts', '/repo/index.ts')
    render(<FileExplorerTreeItem {...defaultProps} file={file} />)
    expect(screen.getByTestId('file-tree-chevron').querySelector('svg')).toBeNull()
  })

  it('draws a collapsed caret for a closed folder', () => {
    const folder = makeFile('src', '/repo/src', true)
    render(<FileExplorerTreeItem {...defaultProps} file={folder} isExpanded={false} />)
    const caret = screen.getByTestId('file-tree-chevron').querySelector('svg')
    expect(caret).not.toBeNull()
    expect(caret?.getAttribute('class')).not.toContain('rotate-90')
  })

  it('rotates the caret open for an expanded folder', () => {
    const folder = makeFile('src', '/repo/src', true)
    render(<FileExplorerTreeItem {...defaultProps} file={folder} isExpanded={true} />)
    const caret = screen.getByTestId('file-tree-chevron').querySelector('svg')
    expect(caret?.getAttribute('class')).toContain('rotate-90')
  })
})

describe('FileExplorerTreeItem row', () => {
  it('sits on the shared sidebar file-row pitch at the default density', () => {
    expect(FILE_TREE_DENSITY_CONFIG.default.rowHeight).toBe(SIDEBAR_FILE_ROW_HEIGHT)
    render(<FileExplorerTreeItem {...defaultProps} file={makeFile('index.ts', '/repo/index.ts')} />)
    expect(screen.getByRole('treeitem').style.height).toBe(`${SIDEBAR_FILE_ROW_HEIGHT}px`)
  })

  it('exposes selection, depth and the delegated-handler path on the treeitem', () => {
    render(
      <FileExplorerTreeItem
        {...defaultProps}
        depth={2}
        isActive
        rowId="file-tree-row-x"
        file={makeFile('x.ts', '/repo/a/b/x.ts')}
      />,
    )
    const row = screen.getByRole('treeitem')
    expect(row).toHaveAttribute('aria-selected', 'true')
    expect(row).toHaveAttribute('aria-level', '3')
    expect(row).toHaveAttribute('id', 'file-tree-row-x')
    expect(row).toHaveAttribute('data-file-path', '/repo/a/b/x.ts')
    expect(row.style.paddingLeft).toBe(`${6 + 2 * defaultProps.indentSize}px`)
  })

  it('shows copy feedback in the trailing slot', () => {
    const file = makeFile('x.ts', '/repo/x.ts')
    render(
      <FileExplorerTreeItem
        {...defaultProps}
        file={file}
        fileFeedback={new Map([[file.path, 'copied-path']])}
      />,
    )
    expect(screen.getByRole('treeitem')).toHaveTextContent('✓ path copied')
  })

  it('swaps the row for the inline name input while creating', () => {
    const onKeyDown = vi.fn()
    const onBlur = vi.fn()
    const file = { ...makeFile('', '/repo/new'), isEditing: true }
    render(
      <FileExplorerTreeItem {...defaultProps} file={file} onKeyDown={onKeyDown} onBlur={onBlur} />,
    )
    expect(screen.queryByRole('treeitem')).toBeNull()
    const input = screen.getByPlaceholderText('file name')
    fireEvent.keyDown(input, { key: 'Enter' })
    fireEvent.blur(input)
    expect(onKeyDown).toHaveBeenCalledWith(expect.anything(), file)
    expect(onBlur).toHaveBeenCalledWith(file)
  })
})
