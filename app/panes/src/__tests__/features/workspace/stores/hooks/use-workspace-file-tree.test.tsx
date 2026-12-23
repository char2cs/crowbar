import { knowThread, resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'
import type { ReactNode } from 'react'
import { describe, it, expect, beforeEach, afterEach, onTestFinished, vi } from 'vitest'
import { act, renderHook, waitFor } from '@testing-library/react'
import { useWorkspaceFileTree } from '@/features/workspace/stores/hooks/use-workspace-file-tree'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { useFileTreeStore } from '@/features/file-explorer/file-explorer-tree-store'
import { findNode } from '@/features/files/file-tree-api'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import type { AppFile } from '@/features/file-system/app-file'
import { toastManager } from '@/lib/interaction/toast-manager'
import {
  heldScopes,
  reconnectStream,
  streamDaemon,
} from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { holding } from '@/core/stream/stream'
import { ApiError } from '@/lib/errors/problem/api-error'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const { fetchFileTree, reconcileBuffers } = vi.hoisted(() => ({
  fetchFileTree: vi.fn(),
  reconcileBuffers: vi.fn(async (_wsId: string) => {}),
}))

vi.mock('@/features/files/file-tree-api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/files/file-tree-api')>()
  return { ...actual, fetchFileTree }
})
vi.mock('@/features/workspace/lib/external-buffer-sync', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/workspace/lib/external-buffer-sync')>()),
  reconcileWorkspaceDocuments: reconcileBuffers,
}))

const rootTree: AppFile[] = [
  { name: 'src', path: 'src', isDir: true, children: undefined },
  { name: 'README.md', path: 'README.md', isDir: false },
]

function setup(wsId = 'ws-test', ready = true) {
  const store = createWorkspaceStore(wsId)
  const wrapper = ({ children }: { children: ReactNode }) => (
    <WorkspaceStoreContext.Provider value={store}>{children}</WorkspaceStoreContext.Provider>
  )
  const hook = renderHook(
    ({ active }) => useWorkspaceFileTree({ wsId, active, chatScopeReady: ready }),
    {
      wrapper,
      initialProps: { active: true },
    },
  )
  return { store, ...hook }
}

const held = () => heldScopes('files:')
const fileChange = (data: unknown) =>
  streamDaemon.deliver({ t: 'signal', scope: 'files:ws-test', kind: 'file_change', data })

beforeEach(() => {
  vi.clearAllMocks()
  knowThread({ projectId: 'p1', repoId: 'r1', wsId: 'ws-test' })
  fetchFileTree.mockResolvedValue(rootTree)
  useFileTreeStore.setState({ expandedPathsByWorkspace: {} })
})

describe('useWorkspaceFileTree', () => {
  it.each([
    ['loads the root tree into the workspace’s own store when first shown', false],
    ['loads the tree while the stream is down', true],
  ])('%s', async (_name, streamDown) => {
    if (streamDown) streamDaemon.drop()
    onTestFinished(() => reconnectStream())
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    expect(fetchFileTree).toHaveBeenCalledWith('ws-test')
    expect(store.getState().files).toEqual(rootTree)
    expect(reconcileBuffers).toHaveBeenCalledWith('ws-test')
  })

  it('does nothing while the workspace has never been shown', () => {
    const store = createWorkspaceStore('ws-test')
    renderHook(
      () => useWorkspaceFileTree({ wsId: 'ws-test', active: false, chatScopeReady: true }),
      {
        wrapper: ({ children }: { children: ReactNode }) => (
          <WorkspaceStoreContext.Provider value={store}>{children}</WorkspaceStoreContext.Provider>
        ),
      },
    )
    expect(fetchFileTree).not.toHaveBeenCalled()
    expect(store.getState().fileTreeStatus).toBe('idle')
  })

  it('retries on the next activation after a failed load', async () => {
    fetchFileTree.mockRejectedValueOnce(new ApiError('boom', 500))
    const { store, rerender } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('failed'))

    rerender({ active: false })
    rerender({ active: true })
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    expect(fetchFileTree).toHaveBeenCalledTimes(2)
  })

  it('a failed tree load reports why', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    onTestFinished(() => toastAdd.mockRestore())
    fetchFileTree.mockRejectedValueOnce(new ApiError('daemon unreachable', 500))
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('failed'))
    expect(toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Load the file tree', description: 'daemon unreachable' }),
    )
  })

  it('a failed check of open files against disk is logged, never toasted', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => {
      toastAdd.mockRestore()
      logged.mockRestore()
    })
    const failure = new ApiError('read failed', 500)
    reconcileBuffers.mockRejectedValueOnce(failure)
    setup()
    await waitFor(() =>
      expect(logged).toHaveBeenCalledWith('Check open files against disk:', failure),
    )
    expect(toastAdd).not.toHaveBeenCalled()
  })

  it('re-lists after the first read when the snapshot lands during it', async () => {
    let attach: () => void = () => {}
    streamDaemon.answer = ({ op, scope }) => {
      if (op === 'sub') attach = () => streamDaemon.deliver({ t: 'synced', scope })
      return []
    }
    let read: (files: AppFile[]) => void = () => {}
    fetchFileTree.mockReturnValueOnce(new Promise<AppFile[]>((resolve) => (read = resolve)))
    const { store, unmount } = setup()
    await waitFor(() => expect(held()).toEqual(['files:ws-test']))
    expect(fetchFileTree).toHaveBeenCalledTimes(1)

    attach()
    fetchFileTree.mockResolvedValueOnce([rootTree[1]])
    read(rootTree)
    await waitFor(() => expect(store.getState().files).toEqual([rootTree[1]]))
    unmount()
    expect(held()).toEqual([])
  })

  const refusal = {
    t: 'closed' as const,
    scope: 'files:ws-test',
    reason: 'refused' as const,
    problem: { code: 'watch_limit', message: 'no file watches left' },
  }

  function watchReports() {
    const toastAdd = vi.spyOn(toastManager, 'add')
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => {
      toastAdd.mockRestore()
      logged.mockRestore()
    })
    return { toastAdd, logged }
  }

  it('keeps a loaded tree when the watch is refused, reporting why with no toast', async () => {
    const { toastAdd, logged } = watchReports()
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(held()).toEqual(['files:ws-test']))

    act(() => streamDaemon.deliver(refusal))

    await waitFor(() => expect(logged).toHaveBeenCalledTimes(1))
    expect(store.getState().fileTreeStatus).toBe('ready')
    expect(store.getState().files).toEqual(rootTree)
    expect(toastAdd).not.toHaveBeenCalled()
  })

  it('lets a tree still loading arrive when the watch is refused', async () => {
    const { logged } = watchReports()
    let read: (files: AppFile[]) => void = () => {}
    fetchFileTree.mockReturnValueOnce(new Promise<AppFile[]>((resolve) => (read = resolve)))
    streamDaemon.answer = ({ op }) => (op === 'sub' ? [refusal] : [])
    const { store } = setup()
    await waitFor(() => expect(logged).toHaveBeenCalledTimes(1))
    expect(store.getState().fileTreeStatus).toBe('loading')

    await act(async () => read(rootTree))

    expect(store.getState().fileTreeStatus).toBe('ready')
    expect(store.getState().files).toEqual(rootTree)
  })

  it('a failed read still fails the tree under a refused watch', async () => {
    watchReports()
    fetchFileTree.mockRejectedValueOnce(new ApiError('boom', 500))
    streamDaemon.answer = ({ op }) => (op === 'sub' ? [refusal] : [])
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('failed'))
  })

  it('re-lists the parent directory on a structural change only', async () => {
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    fetchFileTree.mockClear()
    const onEvent = fileChange

    onEvent({ type: 'modified', path: 'src/a.ts' })
    expect(fetchFileTree).not.toHaveBeenCalled()

    fetchFileTree.mockResolvedValueOnce([
      ...rootTree,
      { name: 'new.ts', path: 'new.ts', isDir: false },
    ])
    onEvent({ type: 'created', path: 'new.ts' })
    await waitFor(() => expect(store.getState().files).toHaveLength(3))
  })

  it('re-lists the root and reconciles open buffers when the stream reconnects', async () => {
    const { store } = setup()
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    fetchFileTree.mockClear()
    reconcileBuffers.mockClear()
    fetchFileTree.mockResolvedValueOnce([rootTree[1]])

    reconnectStream()

    await waitFor(() => expect(store.getState().files).toHaveLength(1))
    expect(reconcileBuffers).toHaveBeenCalledWith('ws-test')
  })

  it('re-lists every loaded folder once on a resync, keeping what is expanded', async () => {
    const dir = (path: string): AppFile => ({
      name: path.split('/').at(-1) ?? path,
      path,
      isDir: true,
      children: undefined,
    })
    const file = (path: string): AppFile => ({
      name: path.split('/').at(-1) ?? path,
      path,
      isDir: false,
    })
    let listings: Record<string, AppFile[]> = {
      '': [dir('src'), file('README.md')],
      src: [dir('src/lib'), dir('src/old')],
      'src/lib': [file('src/lib/a.ts')],
      'src/old': [file('src/old/x.ts')],
    }
    fetchFileTree.mockImplementation(async (_ws: string, path = '') => {
      const listed = listings[path]
      if (!listed) throw new ApiError('no such directory', 404)
      return listed
    })
    useFileTreeStore.setState({
      expandedPathsByWorkspace: { 'ws-test': new Set(['src', 'src/lib', 'src/old']) },
    })
    const { store } = setup()
    const node = (path: string) => findNode(store.getState().files, path)
    await waitFor(() => expect(node('src/lib')?.children).toHaveLength(1))
    await waitFor(() => expect(node('src/old')?.children).toHaveLength(1))
    fetchFileTree.mockClear()
    listings = {
      '': [dir('src'), file('README.md')],
      src: [dir('src/lib')],
      'src/lib': [file('src/lib/b.ts')],
    }

    reconnectStream()

    await waitFor(() => expect(node('src/lib')?.children).toEqual([file('src/lib/b.ts')]))
    await waitFor(() => expect(node('src/old')).toBeNull())
    expect(fetchFileTree.mock.calls.map(([, path]) => path ?? '').sort()).toEqual([
      '',
      'src',
      'src/lib',
      'src/old',
    ])
    expect(useFileTreeStore.getState().isExpanded('ws-test', 'src')).toBe(true)
    expect(useFileTreeStore.getState().isExpanded('ws-test', 'src/lib')).toBe(true)
  })

  it('fetches an expanded folder’s children once, and again if a re-list drops them', async () => {
    const srcChildren: AppFile[] = [{ name: 'index.ts', path: 'src/index.ts', isDir: false }]
    useFileTreeStore.setState({ expandedPathsByWorkspace: { 'ws-test': new Set(['src']) } })
    fetchFileTree.mockImplementation(async (_ws: string, path?: string) =>
      path === 'src' ? srcChildren : rootTree,
    )

    const { store } = setup()
    await waitFor(() => expect(fetchFileTree).toHaveBeenCalledWith('ws-test', 'src'))
    await waitFor(() =>
      expect(store.getState().files.find((f) => f.path === 'src')?.children).toEqual(srcChildren),
    )

    fetchFileTree.mockClear()
    store.getState().fileTreeActions.setFiles(rootTree)
    await waitFor(() =>
      expect(store.getState().files.find((f) => f.path === 'src')?.children).toEqual(srcChildren),
    )
    expect(fetchFileTree).toHaveBeenCalledWith('ws-test', 'src')
  })

  it('an expanded folder that no longer exists leaves the expansion quietly', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    onTestFinished(() => toastAdd.mockRestore())
    useFileTreeStore.setState({
      expandedPathsByWorkspace: { 'ws-test': new Set(['src', 'src/gone']) },
    })
    fetchFileTree.mockImplementation(async (_ws: string, path?: string) => {
      if (path === 'src') throw new ApiError('no such directory', 404)
      return rootTree
    })

    setup()
    await waitFor(() =>
      expect(useFileTreeStore.getState().isExpanded('ws-test', 'src')).toBe(false),
    )
    expect(useFileTreeStore.getState().isExpanded('ws-test', 'src/gone')).toBe(false)
    expect(toastAdd).not.toHaveBeenCalled()
  })

  it('waits for the chat scope before fetching an expanded folder’s children', async () => {
    useFileTreeStore.setState({ expandedPathsByWorkspace: { 'ws-test': new Set(['src']) } })
    const store = createWorkspaceStore('ws-test')
    store.getState().fileTreeActions.setFiles(rootTree)
    renderHook(
      () => useWorkspaceFileTree({ wsId: 'ws-test', active: true, chatScopeReady: false }),
      {
        wrapper: ({ children }: { children: ReactNode }) => (
          <WorkspaceStoreContext.Provider value={store}>{children}</WorkspaceStoreContext.Provider>
        ),
      },
    )
    expect(fetchFileTree).not.toHaveBeenCalled()
  })
})

describe('on an install that has paired a remote host', () => {
  beforeEach(() => {
    resetHostWorld()
    pairRemoteHost('host-1')
    resetKnownThreads()
    knowThread({
      projectId: 'p-remote',
      repoId: 'r1',
      wsId: 'ws-remote',
    })
    knowThread({
      projectId: 'p-local',
      repoId: 'r1',
      wsId: 'ws-local',
    })
  })

  afterEach(() => resetHostWorld())

  it('lists nothing and stays idle until the project list says whose workspace it is', async () => {
    const remote = setup('ws-remote')
    const local = setup('ws-local')
    expect(fetchFileTree).not.toHaveBeenCalled()
    expect(held()).toEqual([])
    expect(remote.store.getState().fileTreeStatus).toBe('idle')
    expect(local.store.getState().fileTreeStatus).toBe('idle')

    act(() => loadProjects(projectOn('p-remote', 'host-1'), projectOn('p-local', 'local')))

    await waitFor(() => expect(remote.store.getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(local.store.getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(held()).toEqual(['files:ws-local']))
    expect(heldScopes('files:', 'host-1')).toEqual(['files:ws-remote'])
  })

  it('does not fetch an expanded folder before the host is known', () => {
    useFileTreeStore.setState({ expandedPathsByWorkspace: { 'ws-remote': new Set(['src']) } })
    const store = createWorkspaceStore('ws-remote')
    store.getState().fileTreeActions.setFiles(rootTree)
    renderHook(
      () => useWorkspaceFileTree({ wsId: 'ws-remote', active: true, chatScopeReady: true }),
      {
        wrapper: ({ children }: { children: ReactNode }) => (
          <WorkspaceStoreContext.Provider value={store}>{children}</WorkspaceStoreContext.Provider>
        ),
      },
    )
    expect(fetchFileTree).not.toHaveBeenCalled()
  })

  it('switching local to remote releases the old scope and no signal on it reaches the new tree', async () => {
    loadProjects(projectOn('p-remote', 'host-1'), projectOn('p-local', 'local'))
    const stores = {
      'ws-local': createWorkspaceStore('ws-local'),
      'ws-remote': createWorkspaceStore('ws-remote'),
    }
    let current: keyof typeof stores = 'ws-local'
    const { rerender } = renderHook(
      () => useWorkspaceFileTree({ wsId: current, active: true, chatScopeReady: true }),
      {
        wrapper: ({ children }: { children: ReactNode }) => (
          <WorkspaceStoreContext.Provider value={stores[current]}>
            {children}
          </WorkspaceStoreContext.Provider>
        ),
      },
    )
    await waitFor(() => expect(stores['ws-local'].getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(held()).toEqual(['files:ws-local']))

    current = 'ws-remote'
    rerender()
    await waitFor(() => expect(stores['ws-remote'].getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(heldScopes('files:', 'host-1')).toEqual(['files:ws-remote']))
    expect(held()).toEqual([])

    fetchFileTree.mockClear()
    streamDaemon.deliver({
      t: 'signal',
      scope: 'files:ws-local',
      kind: 'file_change',
      data: { type: 'created', path: 'new.ts' },
    })
    expect(fetchFileTree).not.toHaveBeenCalled()
  })

  it('revoking the host releases its scope and lists nothing more', async () => {
    loadProjects(projectOn('p-remote', 'host-1'))
    const { store } = setup('ws-remote')
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    await waitFor(() => expect(heldScopes('files:', 'host-1')).toEqual(['files:ws-remote']))
    fetchFileTree.mockClear()

    act(() => useHostConfigStore.getState().removeHost('host-1'))

    expect(holding('host-1', 'files:ws-remote')).toBe(false)
    expect(fetchFileTree).not.toHaveBeenCalled()
  })

  it('re-lists the tree when its host returns, picking up what changed in the gap', async () => {
    loadProjects(projectOn('p-remote', 'host-1'))
    const { store } = setup('ws-remote')
    await waitFor(() => expect(store.getState().fileTreeStatus).toBe('ready'))
    act(() => useHostConfigStore.getState().removeHost('host-1'))
    fetchFileTree.mockClear()
    fetchFileTree.mockResolvedValueOnce([
      ...rootTree,
      { name: 'new.ts', path: 'new.ts', isDir: false },
    ])

    act(() => {
      pairRemoteHost('host-1')
      loadProjects(projectOn('p-remote', 'host-1'))
    })

    await waitFor(() => expect(store.getState().files).toHaveLength(3))
    expect(fetchFileTree.mock.calls.map(([wsId]) => wsId)).toEqual(['ws-remote'])
  })
})
