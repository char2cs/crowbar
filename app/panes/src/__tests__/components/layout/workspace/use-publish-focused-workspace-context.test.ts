import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { useIdeShellWorkspaceRetention } from '@/components/layout/workspace/use-ide-shell-workspace-retention'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { destroyWorkspaceStore } from '@/features/workspace/stores/registry/workspace-store-registry'
import {
  useFocusedWorkspaceContextStore,
  publishFocusedWorkspaceContext,
} from '@/features/window/stores/focus/focused-workspace-context-store'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { nextVersion, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  projectDTO,
  putEntities,
  resetEntities,
  seedRepos,
  type Repo,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const HOME_PATH = '/projects/p1'

const getFocusedWorkspaceContext = () => useFocusedWorkspaceContextStore.getState()

const repo: Repo = {
  id: 'r1',
  projectId: 'p1',
  name: 'crowbar',
  avatarLabel: 'C',
  avatarColor: 'c',
  localPath: '/repos/crowbar',
  defaultWorkspaceId: 'ws-default',
  workspaces: [{ id: 'ws-branch', localPath: '/worktrees/feat-x' } as Repo['workspaces'][number]],
  chats: [{ id: 'branch-chat', repoId: 'r1', title: 'b', order: 0, workspaceId: 'ws-branch' }],
}

function seedHomeChat() {
  writeChat({
    id: 'home-chat',
    workspaceId: 'ws-home',
    title: 'home',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: 'claude',
    working: false,
    version: nextVersion(),
    phase: 'dormant',
    createdAt: '2026-01-01T00:00:00Z',
    order: 0,
  })
}

function openSplit() {
  const { paneActions } = windowPaneStore.getState()
  paneActions.openChat('home-chat', { workspaceId: 'ws-home' })
  const homePane = windowPaneStore.getState().activePaneId
  const branchPane = paneActions.splitPane(homePane, 'horizontal')
  if (!branchPane) throw new Error('split failed')
  paneActions.setActivePane(branchPane)
  paneActions.openChat('branch-chat', { workspaceId: 'ws-branch' })
  return { homePane, branchPane }
}

beforeEach(() => {
  resetEntities()
  seedRepos([repo])
  putEntities('space', [projectDTO({ id: 'p1', root: HOME_PATH })])
  putEntities('folder', [folderRecord({ id: 'wt', spaceId: 'p1', path: '/worktrees/feat-x' })])
  putEntities('thread', [threadRecord({ thread: 'branch-chat', spaceId: 'p1', folderId: 'wt' })])
  resetWindowPaneStoreForTests()
  publishFocusedWorkspaceContext(useFocusedWorkspaceContextStore.getInitialState())
  seedHomeChat()
})

afterEach(() => {
  resetWindowPaneStoreForTests()
  destroyWorkspaceStore('ws-home')
})

const branchFocused = () => {}
const rootFocused = (homePane: string) =>
  act(() => windowPaneStore.getState().paneActions.setActivePane(homePane))

describe('focused workspace context — published where the active workspace is resolved', () => {
  it.each([
    ['a thread in a folder: the folder’s path', branchFocused, 'branch-chat', '/worktrees/feat-x'],
    ['a thread at the Space root: the Space’s path', rootFocused, 'home-chat', HOME_PATH],
  ])('publishes the focused thread, for %s', (_, focus, workspaceId, rootPath) => {
    const { homePane } = openSplit()
    renderHook(() => useIdeShellWorkspaceRetention({ spaceId: 'p1' }))
    focus(homePane)
    expect(getFocusedWorkspaceContext()).toEqual({
      projectId: 'p1',
      workspaceId,
      isProjectHome: false,
      rootPath,
    })
  })

  it('publishes no focused thread on the empty stage', () => {
    renderHook(() => useIdeShellWorkspaceRetention({ spaceId: 'p1' }))
    expect(getFocusedWorkspaceContext()).toMatchObject({ workspaceId: null })
  })
})
