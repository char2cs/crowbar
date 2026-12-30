import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'

const sockets = vi.hoisted(() => ({ opened: [] as string[], refuse: false }))

vi.mock('@/lib/terminal/terminal-socket', () => ({
  openTerminalSocket: (qualified: string) => {
    if (sockets.refuse) throw new Error('dial refused')
    sockets.opened.push(qualified)
    return { onopen: null, onmessage: null, onclose: null, send: vi.fn(), close: vi.fn() }
  },
}))

import { useHostConfigStore } from '@/features/hosts/host-config-store'
import {
  openTerminal,
  terminalCreate,
  terminalKill,
  terminalListLive,
} from '@/lib/terminal/terminal-sessions'
import { getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'

const REMOTE_BASE = 'crowbar://h1/v1/chats/c1/terminals'
const LOCAL_BASE = '/v1/chats/c1/terminals'

const REMOTE_HOST = {
  id: 'h1',
  name: 'Box',
  endpoint: 'box:3737',
  pairedFingerprint: 'ff',
  clientId: 'c1',
}

function respond(status: number, error: string | null, data: unknown) {
  return {
    ok: error === null,
    status,
    json: async () => ({ success: error === null, error, data }),
  }
}

function stubFetch(...responses: ReturnType<typeof respond>[]) {
  const fetchSpy = vi.fn()
  for (const response of responses) fetchSpy.mockResolvedValueOnce(response)
  vi.stubGlobal('fetch', fetchSpy)
  return fetchSpy
}

beforeEach(() => {
  sockets.opened = []
  sockets.refuse = false
  enterShell()
  useHostConfigStore.setState({ hosts: [REMOTE_HOST] })
  getOrCreateHostRuntime(REMOTE_HOST.id).getState().setStatus('up')
})

afterEach(() => {
  leaveShell()
  vi.unstubAllGlobals()
  useHostConfigStore.setState({ hosts: [] })
})

describe('openTerminal', () => {
  it.each([
    ['a plain id', 's1', '/v1/chats/c1/terminals/s1/ws'],
    ['an id that needs escaping', 's 1', '/v1/chats/c1/terminals/s%201/ws'],
  ])('dials %s under its base', (_name, sessionId, path) => {
    openTerminal(sessionId, LOCAL_BASE)
    expect(sockets.opened).toEqual([path])
  })

  it('each view gets its own transport, so closing one never touches another', () => {
    const a = openTerminal('s1', '/b')
    const b = openTerminal('s1', '/b')
    a.close()
    expect(sockets.opened).toHaveLength(2)
    expect(a.alive).toBe(false)
    expect(b.alive).toBe(true)
  })

  it('remembers no base for a terminal whose transport could not be built', async () => {
    sockets.refuse = true
    const fetchSpy = stubFetch()

    expect(() => openTerminal('s7', LOCAL_BASE)).toThrow('dial refused')
    await terminalKill('s7')

    expect(fetchSpy).not.toHaveBeenCalled()
  })
})

describe('terminalKill', () => {
  it.each([
    ['a local base', LOCAL_BASE, '/v1/chats/c1/terminals/s9'],
    ['a remote base', REMOTE_BASE, 'crowbar://h1/v1/chats/c1/terminals/s9'],
  ])('kills under %s the session was opened on', async (_name, base, url) => {
    const fetchSpy = stubFetch(respond(202, null, { id: 's9' }))
    openTerminal('s9', base)
    await terminalKill('s9')
    expect(String(fetchSpy.mock.calls[0][0])).toContain(url)
    expect(fetchSpy.mock.calls[0][1]).toMatchObject({ method: 'DELETE' })
  })

  it('an unknown session sends nothing', async () => {
    const fetchSpy = stubFetch()
    await terminalKill('never-seen')
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('a kill of a session that already exited succeeds', async () => {
    stubFetch(respond(404, 'no such session', null))
    openTerminal('s1', LOCAL_BASE)
    await expect(terminalKill('s1')).resolves.toBeUndefined()
  })

  it('a kill of a session that fails any other way rejects', async () => {
    stubFetch(respond(500, 'pty: kill: permission denied', null))
    openTerminal('s1', LOCAL_BASE)
    await expect(terminalKill('s1')).rejects.toThrow('permission denied')
  })
})

describe('terminalCreate', () => {
  it('POSTs to the base it was handed and records it so a later kill DELETEs under it', async () => {
    const fetchSpy = stubFetch(
      respond(201, null, { sessionId: 'sess-2' }),
      respond(202, null, { id: 'sess-2' }),
    )
    const base = '/v1/threads/chat-7/terminals'

    await expect(terminalCreate(base)).resolves.toBe('sess-2')
    await terminalKill('sess-2')

    expect(String(fetchSpy.mock.calls[0][0])).toContain(base)
    expect(fetchSpy.mock.calls[0][1]).toMatchObject({ method: 'POST' })
    expect(String(fetchSpy.mock.calls[1][0])).toContain(`${base}/sess-2`)
    expect(fetchSpy.mock.calls[1][1]).toMatchObject({ method: 'DELETE' })
  })
})

describe('terminalListLive', () => {
  it('lists live session ids from the one DTO shape every terminals route serves', async () => {
    stubFetch(
      respond(200, null, [
        { id: 'a', status: 'active' },
        { id: 'b', status: 'ended' },
        { id: 'c', status: 'suspended' },
      ]),
    )
    await expect(terminalListLive(LOCAL_BASE)).resolves.toEqual(['a', 'c'])
  })
})
