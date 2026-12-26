import { renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useIconDataUris } from '@/lib/shell/icon-data-uri'

const MAX_BYTES = 256 * 1024

function stubFetch(respond: () => Promise<Response>) {
  const fetchSpy = vi.fn(respond)
  vi.stubGlobal('fetch', fetchSpy)
  return fetchSpy
}

const settled = (data: string | null | undefined) =>
  data?.slice(0, 'data:image/png;base64,'.length) ?? data

const png = (size: number) => new Blob([new Uint8Array(size)], { type: 'image/png' })

const served = (blob: Blob) => async () => ({ ok: true, blob: async () => blob }) as Response

describe('useIconDataUris', () => {
  afterEach(() => vi.unstubAllGlobals())

  it.each([
    ['an icon within the size limit', served(png(4)), 'data:image/png;base64,'],
    ['an oversized icon', served(png(MAX_BYTES + 1)), null],
    ['a missing icon', async () => ({ ok: false }) as Response, null],
    ['an unreachable icon', () => Promise.reject(new Error('offline')), null],
  ])('settles %s', async (_name, respond, expected) => {
    stubFetch(respond)
    const url = `/icons/${_name.replaceAll(' ', '-')}.png`
    const renders = vi.fn()
    const { result } = renderHook(() => {
      renders()
      return useIconDataUris([url])
    })
    await waitFor(() => expect(renders.mock.calls.length).toBeGreaterThan(1))
    expect(settled(result.current.get(url))).toBe(expected)
  })

  it('fetches each url once however many hooks ask for it', async () => {
    const fetchSpy = stubFetch(served(png(4)))
    const url = '/icons/shared.png'
    const first = renderHook(() => useIconDataUris([url]))
    renderHook(() => useIconDataUris([url]))
    await waitFor(() => expect(first.result.current.get(url)).toContain('data:'))
    expect(fetchSpy).toHaveBeenCalledTimes(1)
  })
})
