import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { useIdeShellWorkspaceRetention } from '@/components/layout/workspace/use-ide-shell-workspace-retention'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import {
  resetEntities,
  projectDTO,
  putEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const SPACE_ROOT = '/Users/mateo/projects/rabbyte-labs'

const openChat = (id: string) => windowPaneStore.getState().paneActions.openChat(id)

beforeEach(() => {
  resetEntities()
  resetWindowPaneStoreForTests()
})

afterEach(() => {
  resetWindowPaneStoreForTests()
})

describe('useIdeShellWorkspaceRetention — the shown root of a Space', () => {
  beforeEach(() => {
    putEntities('space', [projectDTO({ id: 'p1', root: SPACE_ROOT })])
    putEntities('folder', [folderRecord({ id: 'wt', spaceId: 'p1', path: '/wt/branch' })])
    putEntities('thread', [
      threadRecord({ thread: 'at-root', spaceId: 'p1' }),
      threadRecord({ thread: 'in-folder', spaceId: 'p1', folderId: 'wt' }),
    ])
  })

  it.each([
    ['a thread at the Space root', 'at-root', 'at-root', SPACE_ROOT],
    ['a thread filed in a folder', 'in-folder', 'in-folder', '/wt/branch'],
    ['the chatless stage', undefined, 'p1', SPACE_ROOT],
  ])('follows %s', (_name, open, effective, path) => {
    if (open) openChat(open)

    const { result } = renderHook(() => useIdeShellWorkspaceRetention({ spaceId: 'p1' }))

    expect(result.current.effectiveActiveWorkspaceId).toBe(effective)
    expect(result.current.sidebarWorkspacePath).toBe(path)
  })
})

describe('useIdeShellWorkspaceRetention — a thread that moved to another folder', () => {
  const file = (folderId: string) => {
    putEntities('thread', [threadRecord({ thread: 'chat-b', spaceId: 'p1', folderId })])
  }

  afterEach(() => {
    act(() =>
      useFocusedWorkspaceContextStore.setState({
        ...useFocusedWorkspaceContextStore.getInitialState(),
      }),
    )
  })

  it('shows the root path of the folder the thread is filed under now', () => {
    putEntities('space', [projectDTO({ id: 'p1', root: '/repos/todo-cli' })])
    putEntities('folder', [
      folderRecord({ id: 'main', spaceId: 'p1' }),
      folderRecord({ id: 'child', spaceId: 'p1', path: '/wt/wobbly' }),
    ])
    file('main')
    windowPaneStore.getState().paneActions.openChat('chat-b', { workspaceId: 'chat-b' })
    const { result } = renderHook(() => useIdeShellWorkspaceRetention({ spaceId: 'p1' }))
    expect(result.current.sidebarWorkspacePath).toBe('/repos/todo-cli')

    act(() => file('child'))

    expect(result.current.sidebarWorkspacePath).toBe('/wt/wobbly')
    expect(useFocusedWorkspaceContextStore.getState()).toMatchObject({
      workspaceId: 'chat-b',
      rootPath: '/wt/wobbly',
    })
  })
})
