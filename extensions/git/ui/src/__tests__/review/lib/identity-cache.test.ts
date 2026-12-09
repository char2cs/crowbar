import { describe, expect, it, vi } from 'vitest'
import { IdentityCache } from '@/review/lib/identity-cache'
import type { IdentityDto } from '@/review/types/identity-dto'

function identity(login: string): IdentityDto {
  return { login, displayName: login, avatarUrl: '' }
}

describe('IdentityCache', () => {
  it('knows nothing before a read lands, then remembers it', async () => {
    const read = vi.fn().mockResolvedValue(identity('octocat'))
    const cache = new IdentityCache(read)
    expect(cache.cached('ws')).toBeNull()

    await expect(cache.resolve('ws')).resolves.toEqual(identity('octocat'))

    expect(cache.cached('ws')).toEqual(identity('octocat'))
    await cache.resolve('ws')
    expect(read).toHaveBeenCalledTimes(1)
  })

  it('shares one read between concurrent callers', async () => {
    const read = vi.fn().mockResolvedValue(identity('shared'))
    const cache = new IdentityCache(read)

    const [first, second] = await Promise.all([cache.resolve('ws'), cache.resolve('ws')])

    expect(first).toBe(second)
    expect(read).toHaveBeenCalledTimes(1)
  })

  it('keeps workspaces apart', async () => {
    const read = vi.fn(async (wsId: string) => identity(wsId))
    const cache = new IdentityCache(read)

    await Promise.all([cache.resolve('a'), cache.resolve('b')])

    expect(cache.cached('a')?.login).toBe('a')
    expect(cache.cached('b')?.login).toBe('b')
  })

  it('answers null on a failed read and reads again next time', async () => {
    const read = vi
      .fn()
      .mockRejectedValueOnce(new Error('502'))
      .mockResolvedValueOnce(identity('back'))
    const cache = new IdentityCache(read)

    await expect(cache.resolve('ws')).resolves.toBeNull()
    expect(cache.cached('ws')).toBeNull()

    await expect(cache.resolve('ws')).resolves.toEqual(identity('back'))
  })
})
