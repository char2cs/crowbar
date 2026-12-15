import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import {
  createFolder,
  placeFolder,
  deleteFolder,
  placeWorkspace,
  createHomeFolder,
  placeHomeFolder,
  deleteHomeFolder,
} from '@/lib/api/sidebar-placement'
import * as homeRows from '@/core/entities/home-rows'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import { OwningChatNotRecordedError } from '@/lib/owning-chat-not-recorded-error'
import { useWorkspaceScopeStore } from '@/lib/workspace-scope-store'

function jsonResponse(data: unknown, status = 200): Response {
  return new Response(JSON.stringify({ success: true, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  fetchMock = vi.fn()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('createFolder', () => {
  it('POSTs .../chats/folders and reshapes {folder, shifted} into FolderDTOs', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        folder: { id: 'f9', type: 'folder', parentId: '', title: 'New folder', order: 0 },
        shifted: [{ id: 'f1', type: 'folder', parentId: '', title: 'F1', order: 1 }],
      }),
    )
    const { folder, shifted } = await createFolder('p1', 'r1', 'New folder', '')
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v0/projects/p1/repos/r1/chats/folders')
    expect(url).not.toContain('/repos/r1/folders')
    expect(JSON.parse(init.body as string)).toEqual({ name: 'New folder', parentId: '' })
    expect(folder).toEqual({
      id: 'f9',
      repoId: 'r1',
      projectId: 'p1',
      parentId: '',
      name: 'New folder',
      order: 0,
    })
    expect(shifted).toEqual([
      { id: 'f1', repoId: 'r1', projectId: 'p1', parentId: '', name: 'F1', order: 1 },
    ])
  })

  it('defaults shifted to [] when the backend omits the field', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({ folder: { id: 'f9', type: 'folder', parentId: '', title: 'X', order: 0 } }),
    )
    const { shifted } = await createFolder('p1', 'r1', 'X', '')
    expect(shifted).toEqual([])
  })
})

describe('placeFolder', () => {
  it('PATCHes .../chats/folders/:folderId and reshapes the response', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        folder: { id: 'f1', type: 'folder', parentId: 'f2', title: 'Renamed', order: 3 },
        shifted: [],
      }),
    )
    const { folder } = await placeFolder('p1', 'r1', 'f1', { parentId: 'f2', order: 3 })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v0/projects/p1/repos/r1/chats/folders/f1')
    expect(init).toMatchObject({
      method: 'PATCH',
      body: JSON.stringify({ parentId: 'f2', order: 3 }),
    })
    expect(folder.name).toBe('Renamed')
  })

  it('splits a shifted locked-branch sibling out of the folder rows', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        folder: { id: 'f1', type: 'folder', parentId: '', title: 'F1', order: 0 },
        shifted: [
          { id: 'f2', type: 'folder', parentId: '', title: 'F2', order: 1 },
          { id: 'ws-locked', type: 'branch', parentId: '', title: '', order: 2 },
        ],
      }),
    )
    const { shifted, shiftedRows } = await placeFolder('p1', 'r1', 'f1', { order: 0 })
    expect(shifted.map((f) => f.id)).toEqual(['f2'])
    expect(shiftedRows).toEqual([{ id: 'ws-locked', parentId: '', order: 2 }])
  })
})

describe('deleteFolder', () => {
  it('DELETEs .../chats/folders/:folderId and returns the promoted-children shift', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        shifted: [{ id: 'f2', type: 'folder', parentId: '', title: 'F2', order: 0 }],
      }),
    )
    const shifted = await deleteFolder('p1', 'r1', 'f1')
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v0/projects/p1/repos/r1/chats/folders/f1')
    expect(init).toMatchObject({ method: 'DELETE' })
    expect(shifted).toEqual([
      { id: 'f2', repoId: 'r1', projectId: 'p1', parentId: '', name: 'F2', order: 0 },
    ])
  })

  it('answers only the promoted folders, never a promoted chat', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        shifted: [
          { id: 'f2', type: 'folder', parentId: '', title: 'F2', order: 0 },
          { id: 'c1', type: 'chat', parentId: '', title: 'A chat', order: 1 },
        ],
      }),
    )
    expect((await deleteFolder('p1', 'r1', 'f1')).map((f) => f.id)).toEqual(['f2'])
  })

  it('defaults to [] on a null body', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ success: true, data: null }), { status: 200 }),
    )
    expect(await deleteFolder('p1', 'r1', 'f1')).toEqual([])
  })
})

describe('placeWorkspace', () => {
  beforeEach(() => {
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-1' })
  })

  it('PATCHes the workspace-addressed placement route, never a chat one', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ workspace: {}, shifted: [] }))

    await placeWorkspace('ws-1', { folderId: 'f-rev', order: 2 })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v0/projects/p1/repos/r1/workspaces/ws-1/placement')
    expect(url).not.toContain('/chats/')
    expect(init.method).toBe('PATCH')
  })

  it('answers the moved row and the shifted siblings, never void', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        workspace: { id: 'ws-1', parentId: 'f-rev', order: 2 },
        shifted: [{ id: 'f1', type: 'folder', parentId: 'f-rev', title: 'F1', order: 3 }],
      }),
    )

    expect(await placeWorkspace('ws-1', { folderId: 'f-rev', order: 2 })).toEqual({
      workspace: { id: 'ws-1', parentId: 'f-rev', order: 2 },
      shifted: [{ id: 'f1', parentId: 'f-rev', order: 3 }],
    })
  })

  it('defaults shifted to [] when the backend omits the field', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ workspace: { id: 'ws-1', parentId: '', order: 0 } }))

    expect((await placeWorkspace('ws-1', { order: 0 })).shifted).toEqual([])
  })

  it('sends the folder as parentId, the field the placement route reads', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ workspace: {}, shifted: [] }))

    await placeWorkspace('ws-1', { folderId: 'f-rev', order: 2 })

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({ parentId: 'f-rev', order: 2 })
  })

  it('omits a field the caller did not set rather than sending an empty one', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ workspace: {}, shifted: [] }))

    await placeWorkspace('ws-1', { order: 0 })

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({ order: 0 })
  })

  it('sends the repo root as an empty parentId, not as an omission', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ workspace: {}, shifted: [] }))

    await placeWorkspace('ws-1', { folderId: '', order: 1 })

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({ parentId: '', order: 1 })
  })
})

function spaceFolder(id: string, parentId: string, order: number, label = id) {
  return { id, spaceId: 'p1', parentId, order, style: { label } }
}

function spaceTree(
  folders: ReturnType<typeof spaceFolder>[],
  threads: { thread: string; folderId?: string; order: number }[] = [],
) {
  return jsonResponse({ spaceId: 'p1', folders, threads })
}

function holdHome(
  folders: { id: string; parentId: string; order: number }[],
  chats: { id: string; parentId: string; order: number }[] = [],
) {
  vi.spyOn(homeRows, 'getHomeTree').mockReturnValue({
    folders: folders.map((f) => ({ ...f, name: f.id })),
    chats,
  } as unknown as ReturnType<typeof homeRows.getHomeTree>)
}

describe('home folders on the space routes', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('createHomeFolder POSTs /v1/spaces/:p/folders and maps the created folder', async () => {
    fetchMock.mockResolvedValue(jsonResponse(spaceFolder('f9', '', 0, 'New')))

    const { folder, shifted, shiftedRows } = await createHomeFolder('p1', 'New', '')

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/spaces/p1/folders')
    expect(init.method).toBe('POST')
    expect(folder).toEqual({
      id: 'f9',
      repoId: '',
      projectId: 'p1',
      parentId: '',
      name: 'New',
      order: 0,
    })
    expect([shifted, shiftedRows]).toEqual([[], []])
  })

  it('placeHomeFolder writes nothing when the folder is not held', async () => {
    holdHome([])

    await expect(placeHomeFolder('p1', 'f1', { order: 0 })).rejects.toThrow(/not held/)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('placeHomeFolder PATCHes, then returns the moved folder and the shifted siblings from the tree', async () => {
    holdHome(
      [
        { id: 'f1', parentId: '', order: 0 },
        { id: 'f2', parentId: '', order: 1 },
      ],
      [{ id: 'c1', parentId: '', order: 2 }],
    )
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ id: 'f2' }))
      .mockResolvedValueOnce(
        spaceTree(
          [spaceFolder('f2', '', 0), spaceFolder('f1', '', 1)],
          [{ thread: 'c1', order: 3 }],
        ),
      )

    const result = await placeHomeFolder('p1', 'f2', { order: 0 })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/spaces/p1/folders/f2')
    expect(init.method).toBe('PATCH')
    expect(fetchMock.mock.calls[1][0]).toBe('/v1/spaces/p1/tree')
    expect(result.folder.order).toBe(0)
    expect(result.shifted.map((f) => [f.id, f.order])).toEqual([
      ['f2', 0],
      ['f1', 1],
    ])
    expect(result.shiftedRows).toEqual([{ id: 'c1', parentId: '', order: 3 }])
  })

  it('placeHomeFolder reports only the held chats whose placement the tree changed', async () => {
    holdHome(
      [{ id: 'f1', parentId: '', order: 0 }],
      [
        { id: 'c1', parentId: '', order: 1 },
        { id: 'c2', parentId: '', order: 2 },
      ],
    )
    fetchMock.mockResolvedValueOnce(jsonResponse({ id: 'f1' })).mockResolvedValueOnce(
      spaceTree(
        [spaceFolder('f1', '', 0)],
        [
          { thread: 'c1', order: 3 },
          { thread: 'c2', order: 2 },
          { thread: 'c3', order: 4 },
        ],
      ),
    )

    const result = await placeHomeFolder('p1', 'f1', { order: 0 })

    expect(result.shiftedRows).toEqual([{ id: 'c1', parentId: '', order: 3 }])
  })

  it('deleteHomeFolder DELETEs the folder and returns the siblings the tree moved', async () => {
    holdHome([
      { id: 'f1', parentId: '', order: 0 },
      { id: 'f2', parentId: '', order: 1 },
    ])
    fetchMock
      .mockResolvedValueOnce(jsonResponse(null))
      .mockResolvedValueOnce(spaceTree([spaceFolder('f2', '', 0)]))

    const shifted = await deleteHomeFolder('p1', 'f1')

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/spaces/p1/folders/f1')
    expect(init.method).toBe('DELETE')
    expect(shifted.map((f) => [f.id, f.order])).toEqual([['f2', 0]])
  })
})

describe('placeWorkspace on a home workspace', () => {
  beforeEach(() => {
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    recordWorkspaceScope({ projectId: 'p1', repoId: '', wsId: 'ws-home', owningChatId: 'c1' })
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('PATCHes the thread-scoped placement route, never a workspace one', async () => {
    holdHome([], [{ id: 'c1', parentId: 'f1', order: 4 }])
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ id: 'c1' }))
      .mockResolvedValueOnce(spaceTree([], [{ thread: 'c1', folderId: 'f1', order: 4 }]))

    const result = await placeWorkspace('ws-home', { order: 1 })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/spaces/p1/threads/c1/placement')
    expect(init.method).toBe('PATCH')
    expect(JSON.parse(init.body as string)).toEqual({ parentId: 'f1', index: 1 })
    expect(result.workspace).toEqual({ id: 'ws-home', parentId: 'f1', order: 1 })
  })

  it('rejects before any write when the owning chat is not held', async () => {
    holdHome([], [])

    await expect(placeWorkspace('ws-home', { order: 1 })).rejects.toBeInstanceOf(
      OwningChatNotRecordedError,
    )
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
