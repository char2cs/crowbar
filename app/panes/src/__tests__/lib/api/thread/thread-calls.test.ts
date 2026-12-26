import { beforeEach, describe, expect, it, vi } from 'vitest'
import { cancelThreadMove, deleteThread, retryThread } from '@/lib/api/thread/thread-calls'

const fetched = vi.hoisted(() => ({ apiFetch: vi.fn(async () => ({})) }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: fetched.apiFetch }))

const space = { id: 's 1', hostId: 'h1' }
const root = 'crowbar://h1/v1/spaces/s%201/threads/t%2F1'

beforeEach(() => fetched.apiFetch.mockClear())

describe('thread calls', () => {
  it.each([
    ['DELETE', '', () => deleteThread(space, 't/1')],
    ['POST', '/retry', () => retryThread(space, 't/1')],
    ['POST', '/move/cancel', () => cancelThreadMove(space, 't/1')],
  ])('sends %s %s to the Space’s host', async (method, rest, call) => {
    await call()

    expect(fetched.apiFetch).toHaveBeenCalledExactlyOnceWith(`${root}${rest}`, { method })
  })
})
