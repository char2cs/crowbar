import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { probeHost } from '@/features/hosts/lib/probe/host-probe'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const HELLO = { success: true, data: { 'min-client-revision': 1 } }
const health = (status: number, headers: Record<string, string> = {}) =>
  new Response(status === 200 ? JSON.stringify(HELLO) : null, { status, headers })

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {}
  pairRemoteHost('h1')
  fetchMock = vi.fn()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  resetHostWorld()
  delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
})

describe('probeHost', () => {
  it('says hello to the host once and says it is up', async () => {
    fetchMock.mockResolvedValue(health(200))

    const probe = await probeHost('h1')

    expect(probe).toEqual({ status: 'up' })
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      'crowbar://h1/v1/hello?client-revision=1',
    ])
  })

  it.each([
    [
      'down when the proxy cannot reach the host',
      503,
      { 'x-crowbar-proxy': 'host-unreachable' },
      'down',
    ],
    [
      'needs-repair when the host presents another identity',
      502,
      { 'x-crowbar-proxy': 'host-identity-changed' },
      'needs-repair',
    ],
    ['needs-repair when the host refuses the token', 401, {}, 'needs-repair'],
  ])('says %s, without retrying', async (_name, code, headers, status) => {
    fetchMock.mockResolvedValue(health(code, headers))

    expect(await probeHost('h1')).toEqual({ status })
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  const envelope = (status: number, body: object) => new Response(JSON.stringify(body), { status })

  it.each([
    [
      'a route that is not there',
      () => new Response('404 page not found', { status: 404 }),
      'update-required',
    ],
    ['a fallback page', () => new Response('<!doctype html>', { status: 200 }), 'update-required'],
    [
      'an upgrade refusal',
      () => envelope(426, { success: false, error: 'Update' }),
      'update-required',
    ],
    [
      'a host that needs a newer client',
      () => envelope(200, { success: true, data: { 'min-client-revision': 2 } }),
      'update-required',
    ],
    [
      'JSON of another shape',
      () => envelope(200, { success: true, data: { ok: 1 } }),
      'update-required',
    ],
    ['the Engine’s own not-found', () => envelope(404, { success: false, error: 'no' }), 'down'],
    ['a server error', () => envelope(500, { success: false, error: 'boom' }), 'down'],
  ])('answers %s as %s', async (_name, answer, status) => {
    fetchMock.mockImplementation(async () => answer())

    expect(await probeHost('h1')).toEqual({ status })
  })

  it('says down when the host never answers, without waiting on the proxy’s own timeout', async () => {
    const deadline = new AbortController()
    const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(deadline.signal)
    fetchMock.mockImplementation(
      (_url: string, init?: RequestInit) =>
        new Promise((_resolve, reject) =>
          init?.signal?.addEventListener('abort', () =>
            reject(new DOMException('aborted', 'AbortError')),
          ),
        ),
    )

    const probe = probeHost('h1')
    deadline.abort(new DOMException('timed out', 'TimeoutError'))

    expect(timeout).toHaveBeenCalledWith(5_000)

    expect(await probe).toEqual({ status: 'down' })
  })
})
