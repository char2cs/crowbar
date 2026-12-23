import { beforeEach, describe, expect, it, vi } from 'vitest'
import { readExtensions } from '@/features/settings/lib/extensions/extensions-read'

const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: api.fetch }))

beforeEach(() => api.fetch.mockReset())

describe('readExtensions', () => {
  it('reads the records, grants and names from the named host', async () => {
    api.fetch.mockImplementation(async (path: string) => {
      if (path === '/v1/permissions') return [{ extension: 'git', capability: 'mcp' }]
      if (path === '/v1/extensions') return { extensions: [{ id: 'git' }], safeMode: {} }
      if (path === '/v1/settings') return [{ key: 'git.x', value: 'true' }]
      return { cursor: 1, extensions: [{ id: 'git', name: 'Git', settings: [{ key: 'git.x' }] }] }
    })

    await expect(readExtensions('h1')).resolves.toEqual({
      records: [{ id: 'git' }],
      grants: [{ extension: 'git', capability: 'mcp' }],
      names: { git: 'Git' },
      declared: { git: [{ key: 'git.x' }] },
      values: [{ key: 'git.x', value: 'true' }],
    })
    expect(api.fetch.mock.calls.map((call) => [call[0], call[3]])).toEqual([
      ['/v1/extensions', 'h1'],
      ['/v1/permissions', 'h1'],
      ['/v1/extensions/contributions', 'h1'],
      ['/v1/settings', 'h1'],
    ])
  })

  it('reads an empty daemon as empty lists', async () => {
    api.fetch.mockResolvedValue(undefined)
    await expect(readExtensions('h1')).resolves.toEqual({
      records: [],
      grants: [],
      names: {},
      declared: {},
      values: [],
    })
  })
})
