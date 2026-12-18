import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useFileExplorerInlineEditing } from '@/features/file-explorer/hooks/action/use-file-explorer-inline-editing'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'

const tree: FileEntry[] = [
  { name: 'src', path: 'src', isDir: true, children: [{ name: 'a.ts', path: 'src/a.ts' }] },
  { name: 'README.md', path: 'README.md' },
]

const keyEvent = (key: string) =>
  ({ key, preventDefault: vi.fn(), stopPropagation: vi.fn() }) as unknown as React.KeyboardEvent

function mount(files: FileEntry[] = tree) {
  const handlers = {
    onUpdateFiles: vi.fn(),
    onRenamePath: vi.fn(),
    onCreateNewFileInDirectory: vi.fn(),
    onCreateNewFolderInDirectory: vi.fn(),
    showAlertDialog: vi.fn(),
  }
  const hook = renderHook(() =>
    useFileExplorerInlineEditing({ workspaceId: 'ws-1', files, rootFolderPath: '/r', ...handlers }),
  )
  return { ...hook, handlers }
}

beforeEach(() => {
  useFileTreeStore.setState({ expandedPathsByWorkspace: {}, selectedFiles: new Set() })
})

describe('useFileExplorerInlineEditing — starting', () => {
  it('puts an editable new file at the top of the tree for a root target', () => {
    const { result, handlers } = mount()

    act(() => result.current.startInlineEditing('', false))

    const [updated] = handlers.onUpdateFiles.mock.calls[0]
    expect(updated[0]).toMatchObject({ name: '', isNewItem: true, isEditing: true, isDir: false })
    expect(updated).toHaveLength(tree.length + 1)
  })

  it('nests the new folder inside the target directory and expands it', () => {
    const { result, handlers } = mount()

    act(() => result.current.startInlineEditing('src', true))

    const [updated] = handlers.onUpdateFiles.mock.calls[0]
    expect(updated[0].children[0]).toMatchObject({ isNewItem: true, isDir: true, path: 'src/' })
    expect(useFileTreeStore.getState().isExpanded('ws-1', 'src')).toBe(true)
  })
})

const newFile: FileEntry = { name: '', path: 'src/', isNewItem: true, isEditing: true }
const newFolder: FileEntry = { ...newFile, isDir: true }
const renaming: FileEntry = { name: 'a.ts', path: 'src/a.ts', isRenaming: true, isEditing: true }

function commit(hook: ReturnType<typeof mount>, item: FileEntry, value: string) {
  act(() => hook.result.current.setEditingValue(value))
  act(() => hook.result.current.handleKeyDown(keyEvent('Enter'), item))
}

describe('useFileExplorerInlineEditing — finishing', () => {
  it.each([
    { name: 'a file', item: newFile, value: 'b.ts', created: 'onCreateNewFileInDirectory' },
    { name: 'a folder', item: newFolder, value: 'lib', created: 'onCreateNewFolderInDirectory' },
  ] as const)('creates $name in the parent directory on Enter', ({ item, value, created }) => {
    const hook = mount()

    commit(hook, item, value)

    expect(hook.handlers[created]).toHaveBeenCalledExactlyOnceWith('src', value)
    expect(hook.result.current.editingValue).toBe('')
  })

  it('renames the path on Enter and clears the editing flag', () => {
    const hook = mount()

    commit(hook, renaming, 'z.ts')

    expect(hook.handlers.onRenamePath).toHaveBeenCalledWith('src/a.ts', 'z.ts')
    expect(hook.handlers.onUpdateFiles).toHaveBeenCalled()
  })

  it('does not rename when the name is unchanged', () => {
    const hook = mount()

    commit(hook, renaming, 'a.ts')

    expect(hook.handlers.onRenamePath).not.toHaveBeenCalled()
  })

  it('alerts instead of creating when the name already exists', () => {
    const hook = mount()

    commit(hook, newFile, 'a.ts')

    expect(hook.handlers.showAlertDialog).toHaveBeenCalledWith(
      'File Already Exists',
      'A file with this name already exists.',
    )
    expect(hook.handlers.onCreateNewFileInDirectory).not.toHaveBeenCalled()
  })

  it('discards the draft row when Enter is pressed on an empty name', () => {
    const hook = mount()

    commit(hook, newFile, '   ')

    expect(hook.handlers.onCreateNewFileInDirectory).not.toHaveBeenCalled()
    expect(hook.handlers.onUpdateFiles).toHaveBeenCalledWith(
      tree.map((f) => expect.objectContaining({ path: f.path })),
    )
  })
})

describe('useFileExplorerInlineEditing — cancelling', () => {
  it('discards the draft row on Escape and swallows the key', () => {
    const hook = mount()
    const escape = keyEvent('Escape')

    act(() => hook.result.current.handleKeyDown(escape, newFile))

    expect(escape.preventDefault).toHaveBeenCalled()
    expect(hook.handlers.onUpdateFiles).toHaveBeenCalled()
    expect(hook.handlers.onCreateNewFileInDirectory).not.toHaveBeenCalled()
  })

  it('ignores keys other than Enter and Escape', () => {
    const hook = mount()
    const other = keyEvent('a')

    act(() => hook.result.current.handleKeyDown(other, newFile))

    expect(other.preventDefault).not.toHaveBeenCalled()
    expect(hook.handlers.onUpdateFiles).not.toHaveBeenCalled()
  })

  it.each([
    { name: 'commits a typed name', value: 'b.ts', created: 1 },
    { name: 'cancels when nothing was typed', value: '', created: 0 },
  ])('blur $name', ({ value, created }) => {
    const hook = mount()
    act(() => hook.result.current.setEditingValue(value))

    act(() => hook.result.current.handleBlur(newFile))

    expect(hook.handlers.onCreateNewFileInDirectory).toHaveBeenCalledTimes(created)
  })
})
