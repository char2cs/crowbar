import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { stubLayout } from '@/__tests__/__mocks__/stub-layout'
import { FileExplorerTree } from '@/features/file-explorer/components/tree/file-explorer-tree'
import type { FileEntry } from '@/features/file-system/file-entry'
import { SIDEBAR_FILE_ROW_HEIGHT } from '@/components/sidebar/row/sidebar-file-row-height'

vi.mock('@/features/file-system/directory/platform', () => ({
  readDirectory: vi.fn(async () => []),
}))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocument: vi.fn(async (ref: unknown) => ({ ref, text: '' })),
}))

const files: FileEntry[] = [
  { name: 'a.ts', path: 'a.ts' },
  { name: 'b.ts', path: 'b.ts' },
  { name: 'c.ts', path: 'c.ts' },
]

function renderTree(onFileOpen = vi.fn()) {
  render(
    <FileExplorerTree
      workspaceId="ws1"
      files={files}
      isLoading={false}
      rootFolderPath="/repos/r1"
      onFileSelect={vi.fn()}
      onFileOpen={onFileOpen}
      onCreateNewFileInDirectory={vi.fn()}
    />,
  )
  return screen.getByRole('tree')
}

describe('FileExplorerTree keyboard', () => {
  it('moves the cursor with the arrow keys and opens the file on Enter', () => {
    const onFileOpen = vi.fn()
    const tree = renderTree(onFileOpen)
    fireEvent.focus(tree)
    expect(tree.getAttribute('aria-activedescendant')).toBe('file-tree-row-a_ts')

    fireEvent.keyDown(tree, { key: 'ArrowDown' })
    fireEvent.keyDown(tree, { key: 'ArrowDown' })
    expect(tree.getAttribute('aria-activedescendant')).toBe('file-tree-row-c_ts')

    fireEvent.keyDown(tree, { key: 'Home' })
    fireEvent.keyDown(tree, { key: 'ArrowDown' })
    fireEvent.keyDown(tree, { key: 'Enter' })
    expect(onFileOpen).toHaveBeenCalledWith('b.ts', false)
  })

  it.each([
    { name: 'the "/" key', open: (tree: HTMLElement) => fireEvent.keyDown(tree, { key: '/' }) },
    {
      name: 'the file-tree-open-search event',
      open: () => fireEvent(window, new Event('file-tree-open-search')),
    },
  ])('opens the filter box on $name', ({ open }) => {
    const tree = renderTree()
    expect(screen.queryByLabelText('Filter files in tree')).toBeNull()

    open(tree)

    expect(screen.getByLabelText('Filter files in tree')).toBeTruthy()
  })

  it('closes the filter box on Escape', () => {
    const tree = renderTree()
    fireEvent.keyDown(tree, { key: '/' })

    fireEvent.keyDown(screen.getByLabelText('Filter files in tree'), { key: 'Escape' })

    expect(screen.queryByLabelText('Filter files in tree')).toBeNull()
  })

  it('puts the cursor on the first match while filtering, and keeps it there on Escape', async () => {
    const tree = renderTree()
    fireEvent.focus(tree)
    fireEvent.keyDown(tree, { key: '/' })
    const input = screen.getByLabelText('Filter files in tree')
    fireEvent.change(input, { target: { value: 'b' } })
    await waitFor(() =>
      expect(tree.getAttribute('aria-activedescendant')).toBe('file-tree-row-b_ts'),
    )

    fireEvent.keyDown(input, { key: 'Escape' })
    expect(screen.queryByLabelText('Filter files in tree')).toBeNull()
    expect(tree.getAttribute('aria-activedescendant')).toBe('file-tree-row-b_ts')
  })
})

describe('FileExplorerTree context menu', () => {
  it('offers no New File in a locked root that gives no reason', async () => {
    onTestFinished(resetEntities)
    const writeDeny = { denied: true, reason: '' }
    putEntities('space', [projectDTO({ id: 's1', root: '/space' })])
    putEntities('folder', [folderRecord({ id: 'f', owner: 'ext', path: '/tree', writeDeny })])
    putEntities('thread', [threadRecord({ thread: 'ws1', folderId: 'f' })])

    fireEvent.contextMenu(renderTree())

    expect(await screen.findByRole('menu')).toBeInTheDocument()
    expect(screen.queryByText('New File')).toBeNull()
  })

  it('New File from the menu leaves its name input focused once the menu has closed', async () => {
    function Harness() {
      const [tree, setTree] = useState(files)
      return (
        <FileExplorerTree
          workspaceId="ws1"
          files={tree}
          isLoading={false}
          rootFolderPath="/repos/r1"
          onFileSelect={vi.fn()}
          onFileOpen={vi.fn()}
          onCreateNewFileInDirectory={vi.fn()}
          onUpdateFiles={setTree}
        />
      )
    }
    onTestFinished(stubLayout())
    render(<Harness />)
    const tree = screen.getByRole('tree')
    tree.focus()
    fireEvent.contextMenu(tree)
    fireEvent.click(await screen.findByText('New File'))
    await waitFor(() => expect(screen.queryByRole('menu')).toBeNull())
    expect(screen.getByRole('textbox')).toHaveFocus()
  })
})

describe('FileExplorerTree virtualisation', () => {
  const originalRect = HTMLElement.prototype.getBoundingClientRect
  beforeEach(() => {
    const rect = { top: 0, left: 0, right: 280, bottom: 400, width: 280, height: 400, x: 0, y: 0 }
    HTMLElement.prototype.getBoundingClientRect = () => ({ ...rect, toJSON: () => rect }) as DOMRect
  })
  afterEach(() => {
    HTMLElement.prototype.getBoundingClientRect = originalRect
  })

  it('lays rows out on the 26px pitch the rows themselves render at', () => {
    const many: FileEntry[] = Array.from({ length: 300 }, (_, i) => ({
      name: `f${String(i).padStart(3, '0')}.ts`,
      path: `f${String(i).padStart(3, '0')}.ts`,
    }))
    const { container } = render(
      <FileExplorerTree
        workspaceId="ws-virtual"
        files={many}
        isLoading={false}
        rootFolderPath="/repos/r1"
        onFileSelect={vi.fn()}
        onFileOpen={vi.fn()}
        onCreateNewFileInDirectory={vi.fn()}
      />,
    )
    const rows = screen.getAllByRole('treeitem')
    expect(rows.length).toBeGreaterThan(0)
    expect(rows.length).toBeLessThan(many.length)
    for (const row of rows) expect(row.style.height).toBe(`${SIDEBAR_FILE_ROW_HEIGHT}px`)

    const body = container.querySelector('#file-tree-results') as HTMLElement
    const spacers = [body.firstElementChild, body.lastElementChild] as HTMLElement[]
    const spacerHeight = spacers.reduce((sum, el) => sum + Number.parseFloat(el.style.height), 0)
    expect(spacerHeight + rows.length * SIDEBAR_FILE_ROW_HEIGHT).toBe(
      many.length * SIDEBAR_FILE_ROW_HEIGHT,
    )
  })
})
