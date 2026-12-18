import { describe, expect, it, vi } from 'vitest'
import { IdentityCache } from '@/review/identity/identity-cache'
import type { IdentityDto } from '@/review/identity/identity-dto'

function identity(login: string): IdentityDto {
  return { login, displayName: login, avatarUrl: '' }
}

describe('IdentityCache', () => {
  const cases = [
    {
      name: 'knows nothing before a read lands, then remembers it',
      run: async () => {
        const read = vi.fn().mockResolvedValue(identity('octocat'))
        const cache = new IdentityCache(read)
        expect(cache.cached('ws')).toBeNull()

        await expect(cache.resolve('ws')).resolves.toEqual(identity('octocat'))

        expect(cache.cached('ws')).toEqual(identity('octocat'))
        await cache.resolve('ws')
        expect(read).toHaveBeenCalledTimes(1)
      },
    },
    {
      name: 'shares one read between concurrent callers',
      run: async () => {
        const read = vi.fn().mockResolvedValue(identity('shared'))
        const cache = new IdentityCache(read)

        const [first, second] = await Promise.all([cache.resolve('ws'), cache.resolve('ws')])

        expect(first).toBe(second)
        expect(read).toHaveBeenCalledTimes(1)
      },
    },
    {
      name: 'keeps workspaces apart',
      run: async () => {
        const read = vi.fn(async (wsId: string) => identity(wsId))
        const cache = new IdentityCache(read)

        await Promise.all([cache.resolve('a'), cache.resolve('b')])

        expect(cache.cached('a')?.login).toBe('a')
        expect(cache.cached('b')?.login).toBe('b')
      },
    },
    {
      name: 'rejects a failed read and reads again next time',
      run: async () => {
        const read = vi
          .fn()
          .mockRejectedValueOnce(new Error('502'))
          .mockResolvedValueOnce(identity('back'))
        const cache = new IdentityCache(read)

        await expect(cache.resolve('ws')).rejects.toThrow('502')
        expect(cache.cached('ws')).toBeNull()

        await expect(cache.resolve('ws')).resolves.toEqual(identity('back'))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
