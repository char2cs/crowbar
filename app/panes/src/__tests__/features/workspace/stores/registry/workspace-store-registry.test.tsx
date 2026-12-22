import { act, cleanup, render } from '@testing-library/react'
import { describe, it, expect, afterEach, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { useActivePaneWorkspaceId } from '@/features/panes/hooks/view/use-chat-workspace-id'
import {
  getOrCreateWorkspaceStore,
  getWorkspaceStore,
  destroyWorkspaceStore,
  getAllActiveWorkspaceIds,
  setActiveWorkspaceId,
  getActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { seedRepos, type Repo } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const repoWithChat = (chatId: string, wsId: string): Repo => ({
  id: 'repo-1',
  name: 'repo-1',
  avatarLabel: 'R',
  avatarColor: '#000000',
  workspaces: [],
  chats: [{ id: chatId, repoId: 'repo-1', title: chatId, order: 0, workspaceId: wsId }],
})

afterEach(() => {
  cleanup()
  getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
  setActiveWorkspaceId(null)
  resetWindowPaneStoreForTests()
  seedRepos([])
  vi.restoreAllMocks()
})

describe('workspace-store-registry', () => {
  it.each([
    ['the same instance for the same wsId', 'ws-a', 'ws-a', true],
    ['different instances for different wsIds', 'ws-x', 'ws-y', false],
  ])('getOrCreate returns %s', (_name, first, second, same) => {
    expect(getOrCreateWorkspaceStore(first) === getOrCreateWorkspaceStore(second)).toBe(same)
  })

  it('destroyWorkspaceStore removes the instance', () => {
    const first = getOrCreateWorkspaceStore('ws-z')
    destroyWorkspaceStore('ws-z')
    const second = getOrCreateWorkspaceStore('ws-z')
    expect(first).not.toBe(second)
  })

  it('getAllActiveWorkspaceIds returns ids of live stores', () => {
    getOrCreateWorkspaceStore('ws-1')
    getOrCreateWorkspaceStore('ws-2')
    const ids = getAllActiveWorkspaceIds()
    expect(ids).toContain('ws-1')
    expect(ids).toContain('ws-2')
  })

  it('getWorkspaceStore returns undefined for an unregistered workspace, without creating one', () => {
    expect(getWorkspaceStore('ws-never-registered')).toBeUndefined()
    expect(getAllActiveWorkspaceIds()).not.toContain('ws-never-registered')
  })

  it('getWorkspaceStore returns the same instance getOrCreateWorkspaceStore already made', () => {
    const created = getOrCreateWorkspaceStore('ws-already-there')
    expect(getWorkspaceStore('ws-already-there')).toBe(created)
  })

  it('getWorkspaceStore returns undefined again once the workspace is destroyed', () => {
    getOrCreateWorkspaceStore('ws-evicted')
    destroyWorkspaceStore('ws-evicted')
    expect(getWorkspaceStore('ws-evicted')).toBeUndefined()
  })

  it('the active id is one value the host writes, cleared with null', () => {
    setActiveWorkspaceId('ws-a')
    expect(getActiveWorkspaceId()).toBe('ws-a')
    setActiveWorkspaceId(null)
    expect(getActiveWorkspaceId()).toBeNull()
  })
})

function WorkspaceSlot({ wsId }: { wsId: string }) {
  getOrCreateWorkspaceStore(wsId)
  return null
}

function Shell() {
  const wsId = useActivePaneWorkspaceId()
  return wsId ? <WorkspaceSlot wsId={wsId} /> : null
}

function renderPhaseUpdates(calls: unknown[][]): string[] {
  return calls
    .filter((call) =>
      call.some(
        (arg) => typeof arg === 'string' && arg.includes('while rendering a different component'),
      ),
    )
    .map((call) => call.join(' '))
}

describe('workspace registry notifications vs. the render path', () => {
  it('minting a store while a registry-subscribed ancestor renders does not setState mid-render', () => {
    const errors = vi.spyOn(console, 'error').mockImplementation(() => {})

    render(<Shell />)

    act(() => {
      seedRepos([repoWithChat('c1', 'ws-a')])
      windowPaneStore.getState().paneActions.openChat('c1', { workspaceId: 'ws-a' })
    })

    expect(renderPhaseUpdates(errors.mock.calls)).toEqual([])
    expect(getAllActiveWorkspaceIds()).toContain('ws-a')
  })
})
