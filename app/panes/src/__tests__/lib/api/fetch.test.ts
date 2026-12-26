import { afterEach, describe, expect, it, vi } from 'vitest'

const install = vi.hoisted(() => ({ localDaemon: true, tauri: false }))
vi.mock('@/features/hosts/lib/transport/local-daemon', () => ({
  hasLocalDaemon: () => install.localDaemon,
}))
vi.mock('@/lib/native/tauri-runtime', () => ({ isTauri: () => install.tauri }))

import { apiBaseFor, apiFetch, apiFetchRaw } from '@/lib/api/fetch'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { ApiError } from '@/lib/errors/problem/api-error'
import { reportBackground, UNREACHED, userWords } from '@/lib/errors/report'
import { noteDaemonChange } from '@/lib/transport/daemon-changes'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import { useDaemonHaltStore } from '@/features/window/stores/notice/daemon-halt-store'

const fastRetry = (attempts: number) => ({
  attempts,
  baseDelayMs: 0,
  maxDelayMs: 0,
  sleep: () => Promise.resolve(),
})

function envelope(data: unknown) {
  return { ok: true, status: 200, json: async () => ({ success: true, data }) }
}

afterEach(() => {
  vi.unstubAllGlobals()
  install.localDaemon = true
  install.tauri = false
  useHostConfigStore.setState({ hosts: [] })
})

describe('apiFetch with no local daemon', () => {
  it('fails a local request at once, without fetching', async () => {
    install.localDaemon = false
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    const read = apiFetch('/v1/projects', undefined, fastRetry(8))

    await expect(read).rejects.toMatchObject({ name: 'ApiError', status: 503, hostId: 'local' })
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

const TRANSPORT_FAILURES: Array<[string, RequestInit | undefined, number, number, string, string]> =
  [
    [
      'does NOT retry a non-GET method on transport rejection',
      { method: 'POST' },
      8,
      1,
      'The connection dropped, so the change may or may not have been applied. Check before trying again.',
      'Load failed',
    ],
    [
      'gives up after the configured attempts and says the daemon was not reached',
      undefined,
      3,
      3,
      UNREACHED,
      'Failed to fetch',
    ],
  ]

const ERROR_RESPONSES: Array<[string, () => unknown, RequestInit | undefined, object]> = [
  [
    'does NOT retry on an HTTP error status',
    () => ({
      ok: false,
      status: 404,
      statusText: 'Not Found',
      json: async () => ({ success: false, error: 'nope' }),
    }),
    undefined,
    { name: 'ApiError', status: 404 },
  ],
  [
    'carries a structured recovery code from an error envelope',
    () => ({
      ok: false,
      status: 409,
      statusText: 'Conflict',
      json: async () => ({
        success: false,
        error: 'delivery outcome is unknown',
        code: 'request_outcome_uncertain',
      }),
    }),
    { method: 'POST' },
    {
      status: 409,
      problem: { code: 'request_outcome_uncertain', message: 'delivery outcome is unknown' },
    },
  ],
  [
    'throws ApiError carrying the status for empty-body error responses',
    () => ({ ok: false, status: 500, statusText: 'Internal Server Error', json: async () => null }),
    undefined,
    { name: 'ApiError', status: 500 },
  ],
  [
    'names a proxy-marked 503 as daemon_unavailable, without retrying it',
    () => ({
      ok: false,
      status: 503,
      statusText: 'Service Unavailable',
      headers: new Headers({ 'x-crowbar-proxy': 'daemon-unavailable' }),
      json: async () => {
        throw new SyntaxError('text/plain')
      },
    }),
    undefined,
    { status: 503, problem: { code: 'daemon_unavailable' } },
  ],
  [
    'leaves an unmarked 503 as a plain daemon answer',
    () => ({
      ok: false,
      status: 503,
      statusText: 'Service Unavailable',
      headers: new Headers(),
      json: async () => ({ success: false, error: 'busy' }),
    }),
    undefined,
    { problem: { code: 'unavailable', message: 'busy' } },
  ],
  [
    'a refusal envelope becomes ApiError.problem with the daemon code and message',
    () => ({
      ok: false,
      status: 409,
      statusText: 'Conflict',
      json: async () => ({ success: false, error: 'held', code: 'conflict' }),
    }),
    { method: 'POST' },
    { problem: { code: 'conflict', message: 'held' } },
  ],
  [
    'a refusal body that is not JSON becomes an internal problem naming the status',
    () =>
      new Response('<html>bad gateway</html>', {
        status: 502,
        statusText: 'Bad Gateway',
        headers: { 'Content-Type': 'text/html' },
      }),
    { method: 'POST' },
    { status: 502, problem: { code: 'internal', message: '502 Bad Gateway' } },
  ],
  [
    'a 200 envelope that refuses carries its code and data',
    () =>
      new Response(
        JSON.stringify({ success: false, error: 'busy', code: 'chat_busy', data: { n: 1 } }),
        { status: 200 },
      ),
    { method: 'POST' },
    { problem: { code: 'chat_busy', message: 'busy' }, data: { n: 1 } },
  ],
]

const EMPTY_SUCCESSES: Array<[string, number]> = [
  ['a 204 No Content success', 204],
  ['a 202 Accepted with no body', 202],
]

describe('apiFetch error responses', () => {
  it.each(ERROR_RESPONSES)('%s', async (_name, response, init, expected) => {
    const fetchMock = vi.fn().mockResolvedValue(response())
    vi.stubGlobal('fetch', fetchMock)

    const err = (await apiFetch('/v1/x', init, fastRetry(8)).catch((e) => e)) as ApiError

    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject(expected)
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it.each(EMPTY_SUCCESSES)('treats %s as undefined, not an error', async (_name, status) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status })))
    await expect(apiFetch('/v1/things', { method: 'POST' })).resolves.toBeUndefined()
  })
})

describe('apiFetch transient-transport retry', () => {
  it.each(TRANSPORT_FAILURES)('%s', async (_name, init, attempts, calls, words, failure) => {
    const fetchMock = vi.fn().mockRejectedValue(new TypeError(failure))
    vi.stubGlobal('fetch', fetchMock)

    const err: unknown = await apiFetch('/v1/projects', init, fastRetry(attempts)).catch((e) => e)

    expect(fetchMock).toHaveBeenCalledTimes(calls)
    expect(userWords(err)).toBe(words)
    expect((err as Error).cause).toBeInstanceOf(TypeError)
  })

  it('retries an idempotent GET on transport rejection, then resolves', async () => {
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError('Load failed'))
      .mockRejectedValueOnce(new TypeError('Load failed'))
      .mockResolvedValueOnce(envelope([{ id: 'p1' }]))
    vi.stubGlobal('fetch', fetchMock)

    const data = await apiFetch<Array<{ id: string }>>('/v1/projects', undefined, fastRetry(8))

    expect(data).toEqual([{ id: 'p1' }])
    expect(fetchMock).toHaveBeenCalledTimes(3)
  })

  it('a background read that never reached the daemon is offline, not a bug to log', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Load failed')))
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})

    const err: unknown = await apiFetch('/v1/projects', undefined, fastRetry(1)).catch((e) => e)
    reportBackground(err, { action: 'Refresh git status' })

    expect(logged).not.toHaveBeenCalled()
    logged.mockRestore()
  })

  it('passes a cancelled request through as the abort it is', async () => {
    const abort = new DOMException('The operation was aborted.', 'AbortError')
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(abort))

    await expect(apiFetch('/v1/projects', { method: 'POST' }, fastRetry(1))).rejects.toBe(abort)
  })

  it('returns data on a first-try success without retrying', async () => {
    const fetchMock = vi.fn().mockResolvedValue(envelope({ ok: true }))
    vi.stubGlobal('fetch', fetchMock)

    const data = await apiFetch<{ ok: boolean }>(
      '/v1/system/prerequisites',
      undefined,
      fastRetry(8),
    )

    expect(data).toEqual({ ok: true })
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})

describe('apiFetch shared reads', () => {
  function parkedFetch() {
    const answers: Array<() => void> = []
    const fetchMock = vi.fn(
      (_url: string) =>
        new Promise((resolve) => {
          answers.push(() => resolve(envelope([{ id: 'c1' }])))
        }),
    )
    vi.stubGlobal('fetch', fetchMock)
    return { fetchMock, answerAll: () => answers.forEach((answer) => answer()) }
  }

  it('an identical GET while one is in flight shares it, each caller getting its own copy', async () => {
    const { fetchMock, answerAll } = parkedFetch()
    const first = apiFetch<Array<{ id: string }>>('/v1/list', undefined, fastRetry(1))
    const second = apiFetch<Array<{ id: string }>>('/v1/list', undefined, fastRetry(1))
    answerAll()
    const [a, b] = await Promise.all([first, second])
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(b).toEqual(a)
    expect(b).not.toBe(a)
  })

  it('a GET asked after a daemon frame or a write gets its own request', async () => {
    const { fetchMock, answerAll } = parkedFetch()
    const reads = [apiFetch('/v1/list', undefined, fastRetry(1))]
    noteDaemonChange()
    reads.push(apiFetch('/v1/list', undefined, fastRetry(1)))
    void apiFetch('/v1/other', { method: 'POST' }, fastRetry(1)).catch(() => {})
    reads.push(apiFetch('/v1/list', undefined, fastRetry(1)))
    answerAll()
    await Promise.all(reads)
    expect(
      fetchMock.mock.calls.filter((call) => String(call[0]).endsWith('/v1/list')),
    ).toHaveLength(3)
  })

  it('a settled read is not reused', async () => {
    const fetchMock = vi.fn(async () => envelope([]))
    vi.stubGlobal('fetch', fetchMock)
    await apiFetch('/v1/list', undefined, fastRetry(1))
    await apiFetch('/v1/list', undefined, fastRetry(1))
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })
})

describe('apiFetch daemon-state refusals', () => {
  it('a daemon_migrating refusal reports the state before it throws', async () => {
    useConnectionStore.setState(useConnectionStore.getInitialState())
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(refusal('daemon_migrating', 'Crowbar is starting')),
    )

    const seen = await apiFetch('/v1/projects', undefined, fastRetry(1)).catch(
      () => useConnectionStore.getState().migrating,
    )

    expect(seen).toEqual({ message: 'Crowbar is starting' })
    useConnectionStore.setState(useConnectionStore.getInitialState())
  })

  it('a daemon_halted refusal halts the daemon before it throws', async () => {
    useDaemonHaltStore.getState().clear()
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(refusal('daemon_halted', 'layout 9 is newer')))

    const seen = await apiFetch('/v1/projects', undefined, fastRetry(1)).catch(
      () => useDaemonHaltStore.getState().message,
    )

    expect(seen).toBe('layout 9 is newer')
    useDaemonHaltStore.getState().clear()
  })
})

function refusal(code: string, error: string): Response {
  return new Response(JSON.stringify({ success: false, error, code }), {
    status: 503,
    statusText: 'Service Unavailable',
  })
}

describe('apiBaseFor', () => {
  const box = {
    id: 'h1',
    name: 'Box',
    endpoint: 'box.local:9443',
    pairedFingerprint: 'ff',
    clientId: 'c1',
  }

  it('returns the existing API_BASE for "local"', () => {
    expect(apiBaseFor('local')).toBe(apiBaseFor('local'))
  })

  it('throws for a remote hostId outside Tauri, without consulting the host store', () => {
    useHostConfigStore.getState().addHost(box)
    expect(() => apiBaseFor('h1')).toThrow(/desktop app/)
  })

  it('returns a crowbar://<hostId> base for a registered remote host under Tauri', () => {
    install.tauri = true
    useHostConfigStore.getState().addHost(box)
    expect(apiBaseFor('h1')).toBe('crowbar://h1')
  })

  it('throws for an unknown remote hostId even under Tauri', () => {
    install.tauri = true
    expect(() => apiBaseFor('no-such-host')).toThrow(/unknown host/)
  })
})

describe('apiFetchRaw content type', () => {
  async function sent(init: RequestInit): Promise<RequestInit> {
    const fetchMock = vi.fn().mockResolvedValue(envelope(null))
    vi.stubGlobal('fetch', fetchMock)
    await apiFetchRaw('/v1/projects', init, fastRetry(1))
    return fetchMock.mock.calls[0][1]
  }

  it.each(['POST', 'post'])('says a bodiless %s is JSON', async (method) => {
    const init = await sent({ method })
    expect(new Headers(init.headers).get('content-type')).toBe('application/json')
  })

  it('keeps the other headers of a POST that names no content type', async () => {
    const init = await sent({ method: 'POST', headers: [['x-operation', 'op-1']] })
    expect(Object.fromEntries(new Headers(init.headers))).toEqual({
      'content-type': 'application/json',
      'x-operation': 'op-1',
    })
  })

  const named: Array<[string, HeadersInit]> = [
    ['record', { 'content-TYPE': 'application/yaml' }],
    ['pair list', [['Content-Type', 'application/yaml']]],
    ['Headers', new Headers({ 'content-type': 'application/yaml' })],
  ]

  it.each(named)('leaves a POST that names one in a %s untouched', async (_form, headers) => {
    const given = { method: 'POST', headers }
    expect(await sent(given)).toBe(given)
  })

  it.each(['GET', 'PUT', 'PATCH', 'DELETE'])('leaves a %s untouched', async (method) => {
    const given = { method }
    expect(await sent(given)).toBe(given)
  })
})

describe('apiFetch greets a remote host first', () => {
  const answered = () => vi.fn().mockResolvedValue(envelope(null))

  function paired() {
    install.tauri = true
    useHostConfigStore.getState().addHost({
      id: 'h1',
      name: 'Box',
      endpoint: 'box.local:9443',
      pairedFingerprint: 'ff',
      clientId: 'c1',
    })
    return getOrCreateHostRuntime('h1').getState()
  }

  afterEach(() => destroyHostRuntime('h1'))

  it('holds a call until the greeting is answered', async () => {
    const fetchMock = answered()
    vi.stubGlobal('fetch', fetchMock)
    const runtime = paired()
    const call = apiFetch('/v1/spaces', undefined, undefined, 'h1')
    runtime.setStatus('probing')
    expect(fetchMock).not.toHaveBeenCalled()
    runtime.setStatus('up')
    await call
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('refuses a host that needs an update without asking it anything', async () => {
    const fetchMock = answered()
    vi.stubGlobal('fetch', fetchMock)
    paired().setStatus('update-required')
    await expect(apiFetch('/v1/spaces', undefined, undefined, 'h1')).rejects.toThrow(
      'Update Crowbar on this host',
    )
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it.each([
    { name: 'the greeting', path: '/v1/hello?client-revision=1', hostId: 'h1' },
    { name: 'a call to the local daemon', path: '/v1/pair/code', hostId: 'local' },
  ])('sends $name without waiting', async ({ path, hostId }) => {
    const fetchMock = answered()
    vi.stubGlobal('fetch', fetchMock)
    paired()
    await apiFetchRaw(path, undefined, undefined, hostId)
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})
