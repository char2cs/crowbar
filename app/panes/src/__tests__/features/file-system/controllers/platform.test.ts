import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/api/fetch', async () => {
  const actual = await vi.importActual<typeof import('@/lib/api/fetch')>('@/lib/api/fetch')
  return { ...actual, apiFetch: vi.fn() }
})

import { apiFetch } from '@/lib/api/fetch'
import { ApiError } from '@/lib/errors/problem/api-error'
import { exists, moveFile, readDirectory } from '@/features/file-system/controllers/platform'
import { setWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

const mockFetch = apiFetch as ReturnType<typeof vi.fn>

const CHAT_BASE = '/v1/threads/chat-1'

beforeEach(() => {
  vi.clearAllMocks()
  setWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-1', owningChatId: 'chat-1' })
})

afterEach(() => {
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
})

describe('readDirectory', () => {
  it('lists a subdirectory through the chat-scoped tree route', async () => {
    mockFetch.mockResolvedValue([
      { name: 'utils', path: 'src/utils', type: 'directory' },
      { name: 'a.ts', path: 'src/a.ts', type: 'file' },
    ])

    const entries = await readDirectory('ws-1', 'src')

    expect(mockFetch).toHaveBeenCalledWith(`${CHAT_BASE}/files/tree?path=src`)
    expect(entries).toEqual([
      { name: 'utils', path: 'src/utils', isDirectory: true, is_dir: true, isFile: false },
      { name: 'a.ts', path: 'src/a.ts', isDirectory: false, is_dir: false, isFile: true },
    ])
  })

  it.each([
    { name: 'the workspace root when the path is empty', path: '', url: `${CHAT_BASE}/files/tree` },
    {
      name: 'a percent-encoded directory path',
      path: 'src/my dir',
      url: `${CHAT_BASE}/files/tree?path=src%2Fmy%20dir`,
    },
  ])('lists $name', async ({ path, url }) => {
    mockFetch.mockResolvedValue([])

    await readDirectory('ws-1', path)

    expect(mockFetch).toHaveBeenCalledWith(url)
  })

  it('propagates a daemon failure instead of answering with an empty listing', async () => {
    mockFetch.mockRejectedValue(new ApiError('boom', 500))
    await expect(readDirectory('ws-1', 'src')).rejects.toThrow('boom')
  })
})

describe('exists', () => {
  it.each([
    {
      name: 'true when the parent listing contains the path',
      path: 'docs/b.md',
      listing: ['docs/a.md', 'docs/b.md'],
      url: `${CHAT_BASE}/files/tree?path=docs`,
      expected: true,
    },
    {
      name: 'false when the parent listing does not contain the path',
      path: 'docs/missing.md',
      listing: ['docs/a.md'],
      url: `${CHAT_BASE}/files/tree?path=docs`,
      expected: false,
    },
    {
      name: 'resolved against the root listing for a workspace-root path',
      path: 'README.md',
      listing: ['README.md'],
      url: `${CHAT_BASE}/files/tree`,
      expected: true,
    },
  ])('is $name', async ({ path, listing, url, expected }) => {
    mockFetch.mockResolvedValue(
      listing.map((entry) => ({ name: entry.split('/').pop(), path: entry, type: 'file' })),
    )

    await expect(exists('ws-1', path)).resolves.toBe(expected)
    expect(mockFetch).toHaveBeenCalledWith(url)
  })

  it('is false when the parent directory itself is missing (404)', async () => {
    mockFetch.mockRejectedValue(new ApiError('not found', 404))
    await expect(exists('ws-1', 'nope/x.md')).resolves.toBe(false)
  })

  it('propagates a non-404 failure rather than reporting "does not exist"', async () => {
    mockFetch.mockRejectedValue(new ApiError('boom', 500))
    await expect(exists('ws-1', 'docs/a.md')).rejects.toThrow('boom')
  })
})

describe('the workspace a file operation addresses', () => {
  it('is the one the caller names, never the active one', async () => {
    setWorkspaceScope({ projectId: 'p1', repoId: 'r2', wsId: 'ws-2', owningChatId: 'chat-2' })
    mockFetch.mockResolvedValue([{ name: 'a.md', path: 'a.md', type: 'file' }])

    await expect(exists('ws-2', 'a.md')).resolves.toBe(true)
    await moveFile('ws-2', 'a.md', 'b.md')

    expect(mockFetch.mock.calls.map((c) => c[0])).toEqual([
      '/v1/threads/chat-2/files/tree',
      '/v1/threads/chat-2/files',
    ])
  })
})
