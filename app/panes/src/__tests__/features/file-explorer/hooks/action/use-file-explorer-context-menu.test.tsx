import { act, render, renderHook, screen, within } from '@testing-library/react'
import { isValidElement, type ReactNode } from 'react'
import { describe, expect, it, onTestFinished, vi } from 'vitest'
import { useFileExplorerContextMenu } from '@/features/file-explorer/hooks/action/use-file-explorer-context-menu'
import { useFileClipboardStore } from '@/features/file-explorer/stores/file-explorer-clipboard-store'
import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { joinPath } from '@/lib/file/file-paths'
import * as documents from '@/lib/api/document/documents'
import { ApiError } from '@/lib/errors/problem/api-error'
import { toastManager } from '@/lib/interaction/toast-manager'

const ROOT = '/root'

function baseOptions() {
  return {
    workspaceId: 'ws-1' as string | null,
    rootFolderPath: ROOT,
    isLocked: false,
    onFileSelect: vi.fn(),
    onCreateNewFileInDirectory: vi.fn(),
    onDeleteRequested: vi.fn(),
    onStartInlineEditing: vi.fn(),
    onOpenAllFilesInDirectory: vi.fn().mockResolvedValue(undefined),
    onUploadFile: vi.fn(),
    onDuplicatePath: vi.fn(),
    onRevealInFinder: vi.fn(),
    onAddFolderToWorkspace: vi.fn(),
    onRemoveFolderFromWorkspace: vi.fn(),
    onRenamePath: vi.fn(),
    isWorkspaceRootPath: (_: string) => false,
    canRemoveWorkspaceRootPath: (_: string) => false,
  }
}

interface MenuProps {
  items: ContextMenuItem[]
  onClose: () => void
}

function findMenuIn(nodes: ReactNode[]): MenuProps | null {
  return nodes.reduce<MenuProps | null>((found, child) => found ?? findMenu(child), null)
}

function findMenu(node: ReactNode): MenuProps | null {
  if (!node || typeof node !== 'object') return null
  if (Array.isArray(node)) return findMenuIn(node)
  if (!isValidElement(node)) return null
  const props = node.props as { items?: unknown; onClose?: () => void; children?: ReactNode }
  if (Array.isArray(props.items)) return props as MenuProps
  return findMenu(props.children ?? null)
}

const findItems = (node: ReactNode) => findMenu(node)?.items ?? null

const mouseEvent = { preventDefault() {}, stopPropagation() {}, pageX: 10, pageY: 10 }

type EntryKind = 'file' | 'dir'

function openMenu(options: ReturnType<typeof baseOptions>, path: string, kind: EntryKind) {
  const { result } = renderHook(() => useFileExplorerContextMenu(options))
  act(() => {
    result.current.handleContextMenu(
      mouseEvent as unknown as React.MouseEvent,
      path,
      kind === 'dir',
    )
  })
  const items = findItems(result.current.contextMenuElement) ?? []
  return { items, labels: items.map((i) => i.label) }
}

function click(items: ContextMenuItem[], label: string) {
  const item = items.find((i) => i.label === label)
  if (!item) throw new Error(`menu item not found: ${label}`)
  act(() => item.onClick())
}

describe('useFileExplorerContextMenu — newly-rendered items', () => {
  it('renders Upload File / Duplicate / Reveal in Finder on a non-root directory', () => {
    const { labels } = openMenu(baseOptions(), 'api', 'dir')
    expect(labels).toContain('Upload File')
    expect(labels).toContain('Duplicate')
    expect(labels).toContain('Reveal in Finder')
    expect(labels).not.toContain('Add Folder to Workspace')
    expect(labels).not.toContain('Remove From Workspace')
  })

  it('gates Upload File to directories (hidden on files) but still shows Duplicate/Reveal', () => {
    const { labels } = openMenu(baseOptions(), 'api/main.go', 'file')
    expect(labels).not.toContain('Upload File')
    expect(labels).not.toContain('Add Folder to Workspace')
    expect(labels).toContain('Duplicate')
    expect(labels).toContain('Reveal in Finder')
    expect(labels).toContain('Rename')
    expect(labels).toContain('Delete')
  })

  it('shows Add Folder to Workspace only on the workspace root, where Duplicate/Rename are hidden', () => {
    const options = { ...baseOptions(), isWorkspaceRootPath: (p: string) => p === ROOT }
    const { labels } = openMenu(options, ROOT, 'dir')
    expect(labels).toContain('Add Folder to Workspace')
    expect(labels).toContain('Upload File')
    expect(labels).not.toContain('Duplicate')
    expect(labels).not.toContain('Rename')
    expect(labels).not.toContain('Delete')
  })

  it('shows Remove From Workspace only when canRemoveWorkspaceRootPath allows it', () => {
    const removable = openMenu(
      { ...baseOptions(), canRemoveWorkspaceRootPath: (p: string) => p === 'extra-root' },
      'extra-root',
      'dir',
    )
    expect(removable.labels).toContain('Remove From Workspace')

    const notRemovable = openMenu(baseOptions(), 'extra-root', 'dir')
    expect(notRemovable.labels).not.toContain('Remove From Workspace')
  })

  it('passes the right path args to each handler', () => {
    const options = {
      ...baseOptions(),
      isWorkspaceRootPath: (p: string) => p === ROOT,
      canRemoveWorkspaceRootPath: (p: string) => p === 'extra-root',
    }

    const file = openMenu(options, 'api/main.go', 'file')
    click(file.items, 'Duplicate')
    expect(options.onDuplicatePath).toHaveBeenCalledWith('api/main.go')
    click(file.items, 'Reveal in Finder')
    expect(options.onRevealInFinder).toHaveBeenCalledWith(joinPath(ROOT, 'api/main.go'))

    const dir = openMenu(options, 'api', 'dir')
    click(dir.items, 'Upload File')
    expect(options.onUploadFile).toHaveBeenCalledWith('api')

    const extra = openMenu(options, 'extra-root', 'dir')
    click(extra.items, 'Remove From Workspace')
    expect(options.onRemoveFolderFromWorkspace).toHaveBeenCalledWith('extra-root')

    const root = openMenu(options, ROOT, 'dir')
    click(root.items, 'Upload File')
    expect(options.onUploadFile).toHaveBeenCalledWith('')
    click(root.items, 'Add Folder to Workspace')
    expect(options.onAddFolderToWorkspace).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['Copy', 'copy'],
    ['Cut', 'cut'],
  ] as const)('%s records the explorer’s workspace with the entry', (label, operation) => {
    useFileClipboardStore.setState({ clipboard: null })
    const { items } = openMenu(
      { ...baseOptions(), workspaceId: 'ws-explorer' },
      'api/main.go',
      'file',
    )

    click(items, label)

    expect(useFileClipboardStore.getState().clipboard).toEqual({
      entries: [{ path: 'api/main.go', is_dir: false }],
      operation,
      wsId: 'ws-explorer',
    })
  })
})

describe('useFileExplorerContextMenu — locked workspace gating', () => {
  const MUTATION_LABELS = [
    'New File',
    'New Folder',
    'Upload File',
    'Duplicate',
    'Rename',
    'Delete',
    'Cut',
  ]
  const READ_ONLY_LABELS = ['Copy Path', 'Copy Relative Path', 'Reveal in Finder', 'Copy']

  it('hides every mutation item on a file while keeping read-only items (locked)', () => {
    const { labels } = openMenu({ ...baseOptions(), isLocked: true }, 'api/main.go', 'file')
    for (const label of MUTATION_LABELS) expect(labels).not.toContain(label)
    expect(labels).toContain('Open')
    expect(labels).toContain('Copy Content')
    for (const label of READ_ONLY_LABELS) expect(labels).toContain(label)
  })

  it('hides directory mutation items but keeps Refresh / Open All / Open in Terminal (locked)', () => {
    const { labels } = openMenu({ ...baseOptions(), isLocked: true }, 'api', 'dir')
    expect(labels).not.toContain('New File')
    expect(labels).not.toContain('New Folder')
    expect(labels).not.toContain('Upload File')
    expect(labels).toContain('Refresh')
    expect(labels).toContain('Open All Files')
    expect(labels).toContain('Collapse All')
    expect(labels).toContain('Open in Terminal')
  })

  it('hides env-template creation on a locked .env file', () => {
    const unlocked = openMenu({ ...baseOptions(), isLocked: false }, '.env', 'file')
    expect(unlocked.labels).toContain('Create .env.example')
    const locked = openMenu({ ...baseOptions(), isLocked: true }, '.env', 'file')
    expect(locked.labels).not.toContain('Create .env.example')
    expect(locked.labels).toContain('Open')
    expect(locked.labels).toContain('Copy Path')
  })

  it('unlocked workspace is unchanged — mutation items present', () => {
    const { labels } = openMenu({ ...baseOptions(), isLocked: false }, 'api/main.go', 'file')
    for (const label of ['Duplicate', 'Rename', 'Delete', 'Cut']) {
      expect(labels).toContain(label)
    }
    const dir = openMenu({ ...baseOptions(), isLocked: false }, 'api', 'dir')
    expect(dir.labels).toContain('Upload File')
    expect(dir.labels).toContain('New File')
    expect(dir.labels).toContain('New Folder')
  })

  it('offers no Upload or env-template item without a workspace to write to', () => {
    const none = { ...baseOptions(), workspaceId: null }
    expect(openMenu(none, 'api', 'dir').labels).not.toContain('Upload File')
    expect(openMenu(none, '.env', 'file').labels).not.toContain('Create .env.example')
  })

  it('defaults to unlocked when isLocked is omitted', () => {
    const { labels } = openMenu(baseOptions(), 'api/main.go', 'file')
    expect(labels).toContain('Rename')
    expect(labels).toContain('Delete')
    expect(labels).toContain('Cut')
  })
})

describe('useFileExplorerContextMenu — failures', () => {
  function spyToasts() {
    const toastAdd = vi.spyOn(toastManager, 'add')
    onTestFinished(() => toastAdd.mockRestore())
    return toastAdd
  }

  function spyRead() {
    const read = vi.spyOn(documents, 'readDocument')
    onTestFinished(() => read.mockRestore())
    return read
  }

  function stubClipboard() {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } })
    onTestFinished(() => void vi.unstubAllGlobals())
    return writeText
  }

  it('Properties names the file, its path and its type', () => {
    const options = baseOptions()
    const { result } = renderHook(() => useFileExplorerContextMenu(options))
    act(() => {
      result.current.handleContextMenu(
        mouseEvent as unknown as React.MouseEvent,
        'api/main.go',
        false,
      )
    })
    click(findItems(result.current.contextMenuElement) ?? [], 'Properties')
    act(() => findMenu(result.current.contextMenuElement)?.onClose())

    render(<>{result.current.contextMenuElement}</>)
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText('main.go')).toBeInTheDocument()
    expect(within(dialog).getByText('api/main.go')).toBeInTheDocument()
    expect(within(dialog).getByText('go')).toBeInTheDocument()
    expect(within(dialog).queryByText('Size')).not.toBeInTheDocument()
  })

  it("copies the file's text as the daemon reads it", async () => {
    const writeText = stubClipboard()
    spyRead().mockResolvedValue({ ref: documents.workspaceRef('ws-1', 'a.ts'), text: 'abc' })
    const { items } = openMenu(baseOptions(), 'a.ts', 'file')

    click(items, 'Copy Content')

    await vi.waitFor(() => expect(writeText).toHaveBeenCalledWith('abc'))
  })

  it('a failed Copy Content reports why', async () => {
    stubClipboard()
    const toastAdd = spyToasts()
    spyRead().mockRejectedValue(new ApiError('permission denied', 403))
    const { items } = openMenu(baseOptions(), 'a.ts', 'file')

    click(items, 'Copy Content')

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Copy the file content',
          description: 'permission denied',
        }),
      ),
    )
  })

  it('a failed env-file creation reports why and writes nothing', async () => {
    const toastAdd = spyToasts()
    spyRead().mockRejectedValue(new ApiError('daemon unreachable', 503))
    const write = vi.spyOn(documents, 'writeDocument')
    onTestFinished(() => write.mockRestore())
    const options = baseOptions()
    const { items } = openMenu(options, '.env', 'file')

    click(items, 'Create .env.example')

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Create .env.example',
          description: 'daemon unreachable',
        }),
      ),
    )
    expect(options.onCreateNewFileInDirectory).not.toHaveBeenCalled()
    expect(write).not.toHaveBeenCalled()
  })
})

describe('useFileExplorerContextMenu — env template', () => {
  function createEnvExample(workspaceId: string) {
    const read = vi.spyOn(documents, 'readDocument').mockImplementation(async (target) => {
      if (!('authority' in target)) throw new Error('read by absolute path')
      if (target.path.endsWith('.env.example')) throw new ApiError('not found', 404, 'not_found')
      return { ref: target, text: 'KEY=secret\n' }
    })
    const write = vi.spyOn(documents, 'writeDocument').mockResolvedValue(undefined as never)
    onTestFinished(() => {
      read.mockRestore()
      write.mockRestore()
    })
    const options = {
      ...baseOptions(),
      workspaceId,
      onCreateNewFileInDirectory: vi.fn().mockResolvedValue('.env.example'),
    }
    const { items } = openMenu(options, '.env', 'file')
    click(items, 'Create .env.example')
    return { read, write }
  }

  it('reads the source and writes the template in the explorer’s workspace', async () => {
    const { read, write } = createEnvExample('ws-a')

    await vi.waitFor(() =>
      expect(write).toHaveBeenCalledExactlyOnceWith(
        expect.objectContaining({ workspaceId: 'ws-a' }),
        expect.stringContaining('KEY='),
      ),
    )
    expect(
      read.mock.calls.map(
        ([t]) => 'authority' in t && t.authority === 'workspace' && t.workspaceId,
      ),
    ).toEqual(['ws-a', 'ws-a'])
  })

  it('offers no template when the tree shows no workspace', () => {
    const { labels } = openMenu({ ...baseOptions(), workspaceId: null }, '.env', 'file')

    expect(labels).not.toContain('Create .env.example')
  })
})
