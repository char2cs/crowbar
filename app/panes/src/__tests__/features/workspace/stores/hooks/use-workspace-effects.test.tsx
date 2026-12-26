import { knowThread } from '@/__tests__/__fixtures__/workspace/known-threads'
import type { ReactNode } from 'react'
import { describe, it, expect, beforeEach, onTestFinished, vi } from 'vitest'
import { act, render, waitFor } from '@testing-library/react'
import { useWorkspaceEffects } from '@/features/workspace/stores/hooks/use-workspace-effects'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import {
  createWorkspaceStore,
  type WorkspaceStore,
} from '@/features/workspace/stores/workspace-store'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { heldScopes, streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const { fetchFileTree } = vi.hoisted(() => ({ fetchFileTree: vi.fn() }))

vi.mock('@/features/files/file-tree-api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/files/file-tree-api')>()
  return { ...actual, fetchFileTree }
})

const held = () => heldScopes('')
const unsubs = () => streamDaemon.sent.filter((r) => r.op === 'unsub')

function Feeds({ store, active }: { store: WorkspaceStore; active: boolean }) {
  return (
    <WorkspaceStoreContext.Provider value={store}>
      <FeedsInner wsId={store.getState().workspaceId} active={active} />
    </WorkspaceStoreContext.Provider>
  )
}

function FeedsInner({ wsId, active }: { wsId: string; active: boolean }): ReactNode {
  useWorkspaceEffects({ wsId, active })
  return null
}

function pairView(a: WorkspaceStore, b: WorkspaceStore) {
  return (active: 'ws-A' | 'ws-B') => (
    <>
      <Feeds store={a} active={active === 'ws-A'} />
      <Feeds store={b} active={active === 'ws-B'} />
    </>
  )
}

const treeOf = (ws: string) => [{ name: `${ws}.ts`, path: `${ws}.ts`, isDir: false }]

beforeEach(() => {
  vi.clearAllMocks()
  for (const ws of ['ws-A', 'ws-B']) {
    knowThread({ projectId: 'p1', repoId: 'r1', wsId: ws, owningChatId: `chat-${ws}` })
  }
  fetchFileTree.mockImplementation(async (ws: string) => treeOf(ws))
})

describe('useWorkspaceEffects across a workspace switch', () => {
  it.each([[['ws-A', 'ws-B', 'ws-A']], [['ws-B', 'ws-A', 'ws-B']]] as const)(
    'keeps warm data and refetches nothing when the active workspace flips %j',
    async (flips) => {
      const a = createWorkspaceStore('ws-A')
      const b = createWorkspaceStore('ws-B')
      const view = pairView(a, b)

      const { rerender } = render(view('ws-A'))
      await waitFor(() => expect(a.getState().fileTreeStatus).toBe('ready'))
      rerender(view('ws-B'))
      await waitFor(() => expect(b.getState().fileTreeStatus).toBe('ready'))

      const treeA = a.getState().files
      fetchFileTree.mockClear()

      for (const next of flips) rerender(view(next))

      expect(fetchFileTree).not.toHaveBeenCalled()
      expect(held()).toEqual(expect.arrayContaining(['files:ws-A', 'files:ws-B']))
      expect(unsubs()).toEqual([])
      expect(a.getState().files).toBe(treeA)
      expect(a.getState().fileTreeStatus).toBe('ready')
    },
  )

  it('never lets one workspace’s tree reach another’s store', async () => {
    const a = createWorkspaceStore('ws-A')
    const b = createWorkspaceStore('ws-B')
    const view = pairView(a, b)

    const { rerender } = render(view('ws-A'))
    await waitFor(() => expect(a.getState().fileTreeStatus).toBe('ready'))

    expect(a.getState().files).toEqual(treeOf('ws-A'))
    expect(b.getState().files).toEqual([])
    expect(fetchFileTree).not.toHaveBeenCalledWith('ws-B')

    rerender(view('ws-B'))
    await waitFor(() => expect(b.getState().fileTreeStatus).toBe('ready'))
    expect(b.getState().files).toEqual(treeOf('ws-B'))
  })

  it('holds files: once shown, keeping it while hidden', async () => {
    const a = createWorkspaceStore('ws-A')
    const { rerender, unmount } = render(<Feeds store={a} active={false} />)
    expect(held()).toEqual([])

    rerender(<Feeds store={a} active />)
    await waitFor(() => expect(a.getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(held()).toEqual(['files:ws-A']))

    rerender(<Feeds store={a} active={false} />)
    expect(unsubs()).toEqual([])
    unmount()
    expect(held()).toEqual([])
  })

  it('holds the files stream for the home workspace', async () => {
    knowThread({ projectId: 'p1', repoId: '', wsId: 'home-ws' })
    const home = createWorkspaceStore('home-ws')
    render(<Feeds store={home} active />)
    await waitFor(() => expect(home.getState().fileTreeStatus).toBe('ready'))

    expect(held()).toContain('files:home-ws')
  })

  const threadIs = (state: 'pending' | 'ready' | 'failed') =>
    putEntities('thread', [threadRecord({ thread: 'ws-new', spaceId: 'p1', state })])
  const folderIs = (kind: 'busy' | 'ready') =>
    putEntities('folder', [
      folderRecord({ id: 'f-new', spaceId: 'p1', forThread: 'ws-new', state: { kind } }),
    ])

  const aboveIs = (kind: 'busy' | 'ready') => {
    const above = { id: 'f-up', spaceId: 'p1', owner: 'git', state: { kind } }
    putEntities('folder', [folderRecord(above)])
    putEntities('thread', [threadRecord({ thread: 'ws-new', spaceId: 'p1', folderId: 'f-up' })])
  }

  it.each([
    ['whose thread is still being set up', () => threadIs('pending')],
    ['whose setup failed', () => threadIs('failed')],
    ['whose folder is still being made', () => folderIs('busy')],
    ['under a folder that is still being made', () => aboveIs('busy')],
  ])('loads nothing of a workspace %s until the folder is there', async (_name, notYet) => {
    onTestFinished(resetEntities)
    const setting = createWorkspaceStore('ws-new')
    knowThread({ projectId: 'p1', repoId: 'r1', wsId: 'ws-new' })
    act(() => notYet())
    render(<Feeds store={setting} active />)

    expect(fetchFileTree).not.toHaveBeenCalled()
    expect(held()).toEqual([])
    expect(setting.getState().fileTreeStatus).toBe('idle')

    act(() => {
      aboveIs('ready')
      threadIs('ready')
      folderIs('ready')
    })

    await waitFor(() => expect(setting.getState().fileTreeStatus).toBe('ready'))
    expect(fetchFileTree).toHaveBeenCalledWith('ws-new')
  })

  it('waits until the thread is listed before loading anything', async () => {
    const race = createWorkspaceStore('ws-race')
    render(<Feeds store={race} active />)

    expect(fetchFileTree).not.toHaveBeenCalled()
    expect(held()).toEqual([])

    knowThread({
      projectId: 'p1',
      repoId: 'r1',
      wsId: 'ws-race',
    })

    await waitFor(() => expect(race.getState().fileTreeStatus).toBe('ready'))
    expect(fetchFileTree).toHaveBeenCalledWith('ws-race')
    await waitFor(() => expect(held()).toContain('files:ws-race'))
  })
})

it('holds no scope of a workspace until the project list says whose it is', async () => {
  resetHostWorld()
  pairRemoteHost('host-1')
  onTestFinished(resetHostWorld)
  knowThread({ projectId: 'p-remote', repoId: 'r1', wsId: 'ws-R' })
  const remote = createWorkspaceStore('ws-R')
  render(<Feeds store={remote} active />)
  expect(held()).toEqual([])
  expect(fetchFileTree).not.toHaveBeenCalled()

  act(() => loadProjects(projectOn('p-remote', 'host-1')))

  await waitFor(() =>
    expect(heldScopes('', 'host-1').sort()).toEqual(['files:ws-R', 'operations', 'spaces']),
  )
  expect(held()).toEqual([])
})
