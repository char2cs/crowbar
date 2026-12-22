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
import { destroyWorkspaceStore } from '@/features/workspace/stores/registry/workspace-store-registry'
import { nextVersion, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  resetEntities,
  projectDTO,
  putEntities,
  seedRepos,
  type Repo,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const repoWithOwnPath: Repo = {
  id: 'r1',
  projectId: 'p1',
  name: 'crowbar',
  avatarLabel: 'C',
  avatarColor: 'c',
  localPath: '/Users/mateo/projects/rabbyte-labs/crowbar',
  workspaces: [],
}

beforeEach(() => {
  resetEntities()
  resetWindowPaneStoreForTests()
})

afterEach(() => {
  resetWindowPaneStoreForTests()
})

describe('useIdeShellWorkspaceRetention — project-home chat, before it resolves via a pane', () => {
  it("resolves sidebarWorkspacePath to the home workspace's REAL path, not the empty state", () => {
    seedRepos([repoWithOwnPath])
    putEntities('space', [projectDTO({ id: 'p1', root: '/Users/mateo/projects/rabbyte-labs' })])
    const { paneActions } = windowPaneStore.getState()
    paneActions.openChat('home-chat-1')

    const { result } = renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: undefined,
        homeWorkspaceId: 'ws-home-1',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: true,
        homeWorkspacePath: '/Users/mateo/projects/rabbyte-labs',
      }),
    )

    expect(result.current.sidebarWorkspacePath).toBe('/Users/mateo/projects/rabbyte-labs')
    expect(result.current.sidebarWorkspacePath).not.toBe('')
    expect(result.current.sidebarWorkspacePath).not.toBe(repoWithOwnPath.localPath)
  })
})

const branchChatRepo: Repo = {
  id: 'r2',
  projectId: 'p1',
  name: 'other-repo',
  avatarLabel: 'O',
  avatarColor: 'o',
  localPath: '/Users/mateo/projects/other-repo',
  workspaces: [],
  chats: [
    { id: 'branch-chat-1', repoId: 'r2', title: 'branch', order: 0, workspaceId: 'ws-other-repo' },
  ],
}

const openChat = (id: string, options?: { workspaceId: string }) =>
  windowPaneStore.getState().paneActions.openChat(id, options)

describe('useIdeShellWorkspaceRetention — effectiveActiveWorkspaceId on the home route', () => {
  it.each([
    {
      name: 'is the home workspace while a project-home chat is open',
      arrange: () => openChat('home-chat-1'),
      effective: 'ws-home-1',
    },
    {
      name: 'is the focused pane workspace, not home, when the active pane holds a thread of its own',
      arrange: () => {
        seedRepos([branchChatRepo])
        openChat('branch-chat-1', { workspaceId: 'ws-other-repo' })
      },
      effective: 'branch-chat-1',
    },
    {
      name: 'falls back to the home workspace when the active pane is the chatless stage',
      arrange: () => seedRepos([repoWithOwnPath]),
      effective: 'ws-home-1',
    },
  ])('$name', ({ arrange, effective }) => {
    arrange()

    const { result } = renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: undefined,
        homeWorkspaceId: 'ws-home-1',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: true,
        homeWorkspacePath: '/Users/mateo/projects/rabbyte-labs',
      }),
    )

    expect(result.current.effectiveActiveWorkspaceId).toBe(effective)
  })
})

describe('useIdeShellWorkspaceRetention — project-home pane, route on a DIFFERENT (repo) workspace of the same project', () => {
  afterEach(() => {
    destroyWorkspaceStore('ws-home-1')
  })

  it("resolves sidebarWorkspacePath to the home workspace's own path even though isHomeRoute is false", () => {
    seedRepos([repoWithOwnPath])
    putEntities('space', [projectDTO({ id: 'p1', root: '/Users/mateo/projects/rabbyte-labs' })])
    const { paneActions } = windowPaneStore.getState()
    writeChat({
      id: 'home-chat-1',
      workspaceId: 'ws-home-1',
      title: 'home-chat-1',
      liveRunnerId: '',
      terminalSessionId: '',
      activeProviderId: 'claude',
      working: false,
      version: nextVersion(),
      phase: 'dormant',
      createdAt: '2026-01-01T00:00:00Z',
      order: 0,
    })
    paneActions.openChat('home-chat-1', { workspaceId: 'ws-home-1' })

    const { result } = renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: 'ws-a',
        homeWorkspaceId: 'ws-home-1',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: false,
        homeWorkspacePath: '/Users/mateo/projects/rabbyte-labs',
      }),
    )

    expect(result.current.sidebarWorkspacePath).toBe('/Users/mateo/projects/rabbyte-labs')
    expect(result.current.sidebarWorkspacePath).not.toBe('')
    expect(result.current.sidebarWorkspacePath).not.toBe(repoWithOwnPath.localPath)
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
    const { result } = renderHook(() =>
      useIdeShellWorkspaceRetention({
        activeWorkspaceId: 'chat-b',
        homeWorkspaceId: 'p1',
        activeProjectIdFromRoute: 'p1',
        isHomeRoute: false,
      }),
    )
    expect(result.current.sidebarWorkspacePath).toBe('/repos/todo-cli')

    act(() => file('child'))

    expect(result.current.sidebarWorkspacePath).toBe('/wt/wobbly')
    expect(useFocusedWorkspaceContextStore.getState()).toMatchObject({
      workspaceId: 'chat-b',
      rootPath: '/wt/wobbly',
    })
  })
})
