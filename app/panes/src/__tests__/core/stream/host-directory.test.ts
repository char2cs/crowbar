import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => vi.resetModules())

describe('host directory', () => {
  it('refuses to be read before an entry binds core', async () => {
    const { hostDirectory } = await import('@/core/stream/host-directory')
    expect(() => hostDirectory()).toThrow('core is not bound: no host directory')
  })

  it('hands core the directory the entry bound', async () => {
    const { bindHostDirectory, hostDirectory } = await import('@/core/stream/host-directory')
    const directory = {
      hosts: () => [{ id: 'devbox' }],
      subscribe: () => () => undefined,
      onRemoved: () => () => undefined,
    }
    bindHostDirectory(directory)
    expect(hostDirectory()).toBe(directory)
  })
})
