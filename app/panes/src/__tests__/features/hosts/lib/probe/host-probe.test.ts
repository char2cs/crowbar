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

  it.each([
    ['update-required when the hello route is not there', 404, 'update-required'],
    ['down on a server error', 500, 'down'],
  ])('says %s', async (_name, code, status) => {
    fetchMock.mockImplementation(async () => new Response('404 page not found', { status: code }))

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
