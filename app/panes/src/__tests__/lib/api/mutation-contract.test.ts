import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { apiFetch } from '@/lib/api/fetch'

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 202 }))
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiFetch empty/204/202 success handling', () => {
  test('treats a 204 No Content success as undefined, not an error', async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }))
    await expect(apiFetch('/v0/things/delete', { method: 'POST' })).resolves.toBeUndefined()
  })

  test('treats a 202 Accepted with no body as undefined', async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 202 }))
    await expect(apiFetch('/v0/things/accept', { method: 'POST' })).resolves.toBeUndefined()
  })

  test('still throws on a real error envelope', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ success: false, error: 'kaboom', data: null }), {
        status: 500,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
    await expect(apiFetch('/v0/things/boom')).rejects.toThrow('kaboom')
  })
})
