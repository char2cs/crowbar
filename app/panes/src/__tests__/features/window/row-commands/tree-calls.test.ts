import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  deleteFolder,
  deleteThread,
  patchFolder,
  postCancelMove,
  postFolder,
  retryFolder,
} from '@/features/window/row-commands/tree-calls'

const fetched = vi.hoisted(() => ({ apiFetch: vi.fn(async () => ({})) }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: fetched.apiFetch }))

const space = { id: 's1', hostId: 'h1' }
const root = 'crowbar://h1/v1/spaces/s1'
const made = { id: 'f', name: 'New folder', parentId: '' }

beforeEach(() => fetched.apiFetch.mockClear())

describe('tree calls', () => {
  it.each([
    ['POST', '/folders', () => postFolder(space, made), made],
    ['PATCH', '/folders/f', () => patchFolder(space, 'f', { name: 'n' }), { name: 'n' }],
    ['DELETE', '/folders/f', () => deleteFolder(space, 'f'), null],
    ['POST', '/folders/f/retry', () => retryFolder(space, 'f'), null],
    ['DELETE', '/threads/t', () => deleteThread(space, 't'), null],
    ['POST', '/threads/t/move/cancel', () => postCancelMove(space, 't'), null],
  ])('sends %s %s to the Space’s host', async (method, path, call, body) => {
    await call()

    const [sent, init] = fetched.apiFetch.mock.calls[0] as unknown as [string, RequestInit]
    expect([init.method, sent]).toEqual([method, `${root}${path}`])
    expect(init.body ? JSON.parse(init.body as string) : null).toEqual(body)
  })
})
