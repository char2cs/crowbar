import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fetchDataUrl } from '@/lib/api/fetch-data-url'

const fetched = vi.fn<typeof fetch>()

beforeEach(() => vi.stubGlobal('fetch', fetched))
afterEach(() => {
  vi.unstubAllGlobals()
  fetched.mockReset()
})

const answer = () => Promise.resolve(new Response('png', { headers: { 'Content-Type': 'x/y' } }))

describe('fetchDataUrl', () => {
  it('gives what the address holds as a data URL', async () => {
    fetched.mockImplementation(answer)
    await expect(fetchDataUrl('http://engine/a')).resolves.toMatch(/^data:x\/y;base64,/)
    expect(fetched).toHaveBeenCalledWith('http://engine/a', { signal: undefined })
  })

  it.each([
    ['a refusal', () => Promise.resolve(new Response('', { status: 404 }))],
    ['no answer', () => Promise.reject(new Error('down'))],
  ])('gives nothing on %s', async (_, failing) => {
    fetched.mockImplementation(failing)
    await expect(fetchDataUrl('http://engine/a')).resolves.toBeNull()
  })

  it('gives nothing to a reader that has gone', async () => {
    fetched.mockImplementation(answer)
    const gone = new AbortController()
    gone.abort()
    await expect(fetchDataUrl('http://engine/a', gone.signal)).resolves.toBeNull()
  })
})
