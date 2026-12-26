import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))

import { renameProject } from '@/lib/project/api'

beforeEach(() => {
  apiFetch.mockReset()
  apiFetch.mockResolvedValue(undefined)
})

describe('project calls', () => {
  it('renameProject addresses its own route', async () => {
    await renameProject('p1', 'n')
    expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: 'n' }),
    })
  })
})
