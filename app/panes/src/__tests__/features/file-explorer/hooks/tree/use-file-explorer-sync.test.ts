import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useFileExplorerSync } from '@/features/file-explorer/hooks/tree/use-file-explorer-sync'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { workspaceRef } from '@/lib/api/document/documents'

function openEditor(path: string): void {
  const spec = { type: 'editor', doc: workspaceRef('ws-1', path), name: path } as const
  act(() => void windowPaneStore.getState().bufferActions.openContent(spec))
}

afterEach(() => windowPaneStore.setState(windowPaneStore.getInitialState(), true))

describe('useFileExplorerSync', () => {
  it.each([
    {
      name: 'reports the open document',
      open: 'src/a.ts',
      activePath: undefined,
      calls: ['src/a.ts'],
    },
    {
      name: 'stays quiet when the path already matches',
      open: 'src/a.ts',
      activePath: 'src/a.ts',
      calls: [],
    },
    {
      name: 'follows a different open document',
      open: 'src/b.ts',
      activePath: 'src/a.ts',
      calls: ['src/b.ts'],
    },
    {
      name: 'clears a stale path when nothing is open',
      open: null,
      activePath: 'src/a.ts',
      calls: [''],
    },
    {
      name: 'stays quiet when nothing is open and nothing is active',
      open: null,
      activePath: undefined,
      calls: [],
    },
  ])('$name', ({ open, activePath, calls }) => {
    const updateActivePath = vi.fn()
    if (open) openEditor(open)

    renderHook(() => useFileExplorerSync({ activePath, updateActivePath }))

    expect(updateActivePath.mock.calls.map(([path]) => path)).toEqual(calls)
  })

  it('follows the editor as another document becomes active', () => {
    const updateActivePath = vi.fn()
    openEditor('src/a.ts')
    renderHook(() => useFileExplorerSync({ activePath: 'src/a.ts', updateActivePath }))

    openEditor('src/b.ts')

    expect(updateActivePath).toHaveBeenCalledWith('src/b.ts')
  })
})
