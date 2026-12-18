import { describe, it, expect, vi, beforeEach } from 'vitest'

const { apiFetch } = vi.hoisted(() => ({ apiFetch: vi.fn() }))

vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))
vi.mock('@/lib/workspace/scope/workspace-scope-url', () => ({
  filesBaseForWorkspace: (wsId: string) => `/v1/threads/chat-for-${wsId}/files`,
}))

import {
  copyFileNode,
  createFileNode,
  fetchFileTree,
  findNode,
  mergeChildren,
  renameFileNode,
  deleteFileNode,
} from '@/features/files/lib/file-tree-api'

const JSON_HEADERS = { 'Content-Type': 'application/json' }
const FILES_URL = '/v1/threads/chat-for-ws1/files'

beforeEach(() => {
  vi.clearAllMocks()
  apiFetch.mockResolvedValue(undefined)
})

describe('file-tree-api mutations', () => {
  it.each([
    {
      name: 'createFileNode POSTs {path, type:"file"}',
      call: () => createFileNode('ws1', 'src/new.ts', 'file'),
      url: FILES_URL,
      method: 'POST',
      body: { path: 'src/new.ts', type: 'file' },
    },
    {
      name: 'createFileNode POSTs type:"dir" for folders',
      call: () => createFileNode('ws1', 'src/sub', 'dir'),
      url: FILES_URL,
      method: 'POST',
      body: { path: 'src/sub', type: 'dir' },
    },
    {
      name: 'renameFileNode PATCHes {path, newPath}',
      call: () => renameFileNode('ws1', 'a.ts', 'b.ts'),
      url: FILES_URL,
      method: 'PATCH',
      body: { path: 'a.ts', newPath: 'b.ts' },
    },
    {
      name: 'deleteFileNode DELETEs {path}',
      call: () => deleteFileNode('ws1', 'gone.ts'),
      url: FILES_URL,
      method: 'DELETE',
      body: { path: 'gone.ts' },
    },
    {
      name: 'copyFileNode POSTs {sourcePath, destPath} to the copy verb in a single call',
      call: () => copyFileNode('ws1', 'img.png', 'img copy.png'),
      url: `${FILES_URL}/copy`,
      method: 'POST',
      body: { sourcePath: 'img.png', destPath: 'img copy.png' },
    },
  ])('$name', async ({ call, url, method, body }) => {
    await call()

    expect(apiFetch.mock.calls).toEqual([
      [url, { method, headers: JSON_HEADERS, body: JSON.stringify(body) }],
    ])
  })
})

describe('fetchFileTree', () => {
  const fetchOne = async (node: object) => {
    apiFetch.mockResolvedValue([node])
    return (await fetchFileTree('ws1'))[0]
  }

  it('maps a directory with no children to children: undefined (not loaded)', async () => {
    const f = await fetchOne({ name: 'src', path: 'src', type: 'directory' })
    expect(f).toMatchObject({ name: 'src', path: 'src', isDir: true, isFile: false })
    expect(f.children).toBeUndefined()
  })

  it('maps a file and carries gitStatus', async () => {
    const f = await fetchOne({
      name: 'a.ts',
      path: 'src/a.ts',
      type: 'file',
      gitStatus: 'modified',
    })
    expect(f).toMatchObject({ isDir: false, isFile: true, gitStatus: 'modified' })
  })

  it('maps loaded children recursively, an empty loaded directory to []', async () => {
    const f = await fetchOne({
      name: 'src',
      path: 'src',
      type: 'directory',
      children: [{ name: 'empty', path: 'src/empty', type: 'directory', children: [] }],
    })
    expect(f.children?.[0]).toMatchObject({ path: 'src/empty', children: [] })
  })

  it.each([
    { name: 'the root route with no path', path: undefined, url: `${FILES_URL}/tree` },
    {
      name: 'an encoded path query for a subdirectory',
      path: 'src/utils',
      url: `${FILES_URL}/tree?path=src%2Futils`,
    },
  ])('hits $name', async ({ path, url }) => {
    apiFetch.mockResolvedValue([])

    await fetchFileTree('ws1', path)

    expect(apiFetch).toHaveBeenCalledWith(url)
  })
})

describe('findNode / mergeChildren', () => {
  const tree = [
    { name: 'src', path: 'src', isDir: true, children: undefined },
    { name: 'README.md', path: 'README.md', isDir: false },
  ]

  it('finds a top-level node', () => {
    expect(findNode(tree, 'src')?.name).toBe('src')
    expect(findNode(tree, 'missing')).toBeNull()
  })

  it('merges children into the target directory immutably', () => {
    const child = { name: 'a.ts', path: 'src/a.ts', isDir: false }
    const next = mergeChildren(tree, 'src', [child])
    expect(findNode(next, 'src')?.children).toEqual([child])
    expect(tree[0].children).toBeUndefined()
    expect(next[1]).toBe(tree[1])
  })

  it('finds and merges into a nested directory', () => {
    const nested = mergeChildren(tree, 'src', [
      { name: 'utils', path: 'src/utils', isDir: true, children: undefined },
    ])
    const deeper = mergeChildren(nested, 'src/utils', [
      { name: 'noop.ts', path: 'src/utils/noop.ts', isDir: false },
    ])
    expect(findNode(deeper, 'src/utils')?.children?.[0].name).toBe('noop.ts')
  })
})
