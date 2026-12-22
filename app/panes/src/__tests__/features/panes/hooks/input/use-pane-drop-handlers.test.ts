import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { openDocumentsAtPaths, useTauriFileDrop } = vi.hoisted(() => ({
  openDocumentsAtPaths: vi.fn(async () => {}),
  useTauriFileDrop: vi.fn(),
}))
vi.mock('@/features/editor/documents/open/open-document', () => ({ openDocumentsAtPaths }))
vi.mock('@/features/file-system/lib/tauri-file-drop', () => ({ useTauriFileDrop }))

import { usePaneDropHandlers } from '@/features/panes/hooks/input/use-pane-drop-handlers'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'

describe('usePaneDropHandlers', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetWindowPaneStoreForTests()
    setActiveWorkspaceId('ws-in-view')
  })

  it('opens files dropped from the OS into the pane they landed on', async () => {
    const container = document.createElement('div')
    renderHook(() => usePaneDropHandlers(ROOT_PANE_ID, { current: container }))
    const [, onDrop] = useTauriFileDrop.mock.calls.at(-1) as [unknown, (paths: string[]) => void]

    await act(async () => onDrop(['/disk/src/a.ts']))

    expect(openDocumentsAtPaths).toHaveBeenCalledExactlyOnceWith(['/disk/src/a.ts'], ROOT_PANE_ID)
  })
})
