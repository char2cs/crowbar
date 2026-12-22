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

describe('focused workspace context — published where the active workspace is resolved', () => {
  it('home route, branch pane focused: context is the branch repo workspace', () => {
    openSplit()
    renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: undefined,
        homeWorkspaceId: 'ws-home',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: true,
        homeWorkspacePath: HOME_PATH,
        projectPath: HOME_PATH,
      }),
    )
    expect(getFocusedWorkspaceContext()).toEqual({
      projectId: 'p1',
      workspaceId: 'branch-chat',
      isProjectHome: false,
      rootPath: '/worktrees/feat-x',
    })
  })

  it('focus moves to a thread at the Space root: its root path is the Space’s', () => {
    const { homePane } = openSplit()
    renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: undefined,
        homeWorkspaceId: 'ws-home',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: true,
        homeWorkspacePath: HOME_PATH,
        projectPath: HOME_PATH,
      }),
    )
    act(() => windowPaneStore.getState().paneActions.setActivePane(homePane))
    expect(getFocusedWorkspaceContext()).toEqual({
      projectId: 'p1',
      workspaceId: 'home-chat',
      isProjectHome: false,
      rootPath: HOME_PATH,
    })
  })

  it.each([
    {
      name: 'no split, repo route: context is the routed workspace',
      arrange: () => {
        seedRepos([])
        windowPaneStore.getState().paneActions.openChat('routed-chat', { workspaceId: 'ws-routed' })
      },
      input: { activeWorkspaceId: 'ws-routed', homeWorkspaceId: 'ws-home', isHomeRoute: false },
      context: { workspaceId: 'ws-routed', isProjectHome: false },
    },
    {
      name: 'repo route, empty stage: no workspace is focused',
      arrange: () => undefined,
      input: { activeWorkspaceId: 'ws-default', homeWorkspaceId: 'ws-home', isHomeRoute: false },
      context: { workspaceId: null },
    },
    {
      name: 'home route, nothing focused and home unresolved: still project home, no repo',
      arrange: () => undefined,
      input: { activeWorkspaceId: undefined, homeWorkspaceId: null, isHomeRoute: true },
      context: { workspaceId: null, isProjectHome: true },
    },
  ])('$name', ({ arrange, input, context }) => {
    arrange()
    renderHook(() =>
      useIdeShellWorkspaceRetention({
        ...input,
        activeProjectIdFromRoute: 'p1',
        homeWorkspacePath: input.homeWorkspaceId ? HOME_PATH : null,
        projectPath: HOME_PATH,
      }),
    )
    expect(getFocusedWorkspaceContext()).toMatchObject(context)
  })
})
