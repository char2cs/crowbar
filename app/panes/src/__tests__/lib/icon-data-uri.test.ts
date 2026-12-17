import { renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useIconDataUris } from '@/lib/icon-data-uri'

const MAX_BYTES = 256 * 1024

function stubFetch(response: Partial<Response> | Error) {
  const fetchSpy = vi.fn(async () => {
    if (response instanceof Error) throw response
    return response as Response
  })
  vi.stubGlobal('fetch', fetchSpy)
  return fetchSpy
}

const settled = (data: string | null | undefined) =>
  data === undefined || data === null ? data : data.slice(0, 'data:image/png;base64,'.length)

const png = (size: number) => new Blob([new Uint8Array(size)], { type: 'image/png' })

describe('useIconDataUris', () => {
  afterEach(() => vi.unstubAllGlobals())

  it.each([
    [
      'an icon within the size limit',
      { ok: true, blob: async () => png(4) },
      'data:image/png;base64,',
    ],
    ['an oversized icon', { ok: true, blob: async () => png(MAX_BYTES + 1) }, null],
    ['a missing icon', { ok: false }, null],
    ['an unreachable icon', new Error('offline'), null],
  ])('settles %s', async (_name, response, expected) => {
    stubFetch(response as Partial<Response> | Error)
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
    const fetchSpy = stubFetch({ ok: true, blob: async () => png(4) })
    const url = '/icons/shared.png'
    const first = renderHook(() => useIconDataUris([url]))
    renderHook(() => useIconDataUris([url]))
    await waitFor(() => expect(first.result.current.get(url)).toContain('data:'))
    expect(fetchSpy).toHaveBeenCalledTimes(1)
  })
})
