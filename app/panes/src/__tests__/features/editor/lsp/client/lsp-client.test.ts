import {
  forgetThread,
  knowThread,
  resetKnownThreads,
} from '@/__tests__/__fixtures__/workspace/known-threads'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

const { apiFetch } = vi.hoisted(() => ({
  apiFetch: vi.fn(async (..._args: unknown[]): Promise<unknown> => null),
}))

vi.mock('@/lib/api/fetch', () => ({ apiFetch }))

import * as hostResolve from '@/lib/host/host-resolve'
import { LspClient } from '@/features/editor/lsp/client/lsp-client'
import { holding, watchScope } from '@/core/stream/stream'
import { reconnectStream, streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { toastManager } from '@/lib/interaction/toast-manager'

const SCOPE_1 = 'lsp:w1'
const SCOPE_2 = 'lsp:w2'

const posts = () => apiFetch.mock.calls.map((c) => String(c[0]))
const postsTo = (suffix: string) => posts().filter((p) => p.endsWith(suffix))
const bodyOf = (index: number) =>
  JSON.parse(String((apiFetch.mock.calls[index]?.[1] as RequestInit).body)) as unknown

const signal = (scope: string, data: unknown) =>
  streamDaemon.deliver({ t: 'signal', scope, kind: 'diagnostics', data })
const lspHeld = () =>
  ['lsp:w1', 'lsp:w2', 'lsp:w3', 'lsp:home-ws'].filter((scope) => holding('local', scope))

const diag = (filePath: string) => ({
  filePath,
  range: { start: { line: 0, character: 0 }, end: { line: 0, character: 1 } },
  severity: 'error',
  message: 'boom',
})

const subscribed: (() => void)[] = []
const subscribe = hostResolve.subscribeHostResolution
vi.spyOn(hostResolve, 'subscribeHostResolution').mockImplementation((onChange) => {
  const stop = subscribe(onChange)
  subscribed.push(stop)
  return stop
})

afterEach(() => {
  for (const wsId of ['w1', 'w2', 'w3']) forgetThread(wsId)
  for (const stop of subscribed.splice(0)) stop()
})

beforeEach(() => {
  apiFetch.mockReset()
  apiFetch.mockResolvedValue(null)
  resetKnownThreads()
  knowThread({ projectId: 'p', repoId: 'r', wsId: 'w1' })
  knowThread({ projectId: 'p', repoId: 'r', wsId: 'w2' })
})

describe('LspClient document sync', () => {
  it("addresses each document to its own workspace's chat", async () => {
    const client = new LspClient()
    await client.documentOpen('w1', 'src/a.ts', () => 'one', 'typescript')
    await client.documentOpen('w2', 'src/a.ts', () => 'two', 'typescript')
    await client.documentSave('w2', 'src/a.ts')
    await client.documentClose('w1', 'src/a.ts')

    expect(posts()).toEqual([
      '/v1/threads/w1/lsp/didOpen',
      '/v1/threads/w2/lsp/didOpen',
      '/v1/threads/w2/lsp/didSave',
      '/v1/threads/w1/lsp/didClose',
    ])
    expect(bodyOf(1)).toEqual({ path: 'src/a.ts', languageId: 'typescript', text: 'two' })
  })

  it('opens a document once however many panes hold it, and closes it with the last', async () => {
    const client = new LspClient()
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    expect(postsTo('/didOpen')).toHaveLength(1)

    await client.documentClose('w1', 'a.ts')
    expect(postsTo('/didClose')).toHaveLength(0)
    await client.documentClose('w1', 'a.ts')
    expect(postsTo('/didClose')).toHaveLength(1)

    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    expect(postsTo('/didOpen')).toHaveLength(2)
  })

  it.each(['documentClose', 'documentSave'] as const)(
    '%s for a document that is not open sends nothing',
    async (method) => {
      await new LspClient()[method]('w1', 'never.ts')
      expect(apiFetch).not.toHaveBeenCalled()
    },
  )

  it('defers didOpen until the thread is listed, with the latest text', async () => {
    const client = new LspClient()
    await client.documentOpen('w3', 'a.ts', () => 'old', 'typescript')
    client.scheduleChange('w3', 'a.ts', () => 'new')
    await client.flushChange('w3', 'a.ts')
    expect(apiFetch).not.toHaveBeenCalled()
    expect(lspHeld()).toEqual([])

    knowThread({ projectId: 'p', repoId: 'r', wsId: 'w3' })

    expect(posts()).toEqual(['/v1/threads/w3/lsp/didOpen'])
    expect(bodyOf(0)).toEqual({ path: 'a.ts', languageId: 'typescript', text: 'new' })
    expect(lspHeld()).toEqual(['lsp:w3'])
    await client.documentClose('w3', 'a.ts')
    expect(lspHeld()).toEqual([])
  })

  it('a document closed before its deferred didOpen went out is never sent', async () => {
    const client = new LspClient()
    await client.documentOpen('w3', 'a.ts', () => 'code', 'typescript')
    await client.documentClose('w3', 'a.ts')
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'w3' })
    expect(apiFetch).not.toHaveBeenCalled()
    expect(lspHeld()).toEqual([])
  })

  it('the home workspace has no LSP surface', async () => {
    knowThread({ projectId: 'p', repoId: '', wsId: 'home-ws' })
    const client = new LspClient()
    client.onDiagnosticsUpdate('home-ws', () => {})
    await client.documentOpen('home-ws', 'a.md', () => 'x', 'markdown')
    expect(apiFetch).not.toHaveBeenCalled()
    expect(lspHeld()).toEqual([])
  })

  it('reopen re-sends didOpen only for an open document', async () => {
    const client = new LspClient()
    await client.reopen('w1', 'a.ts', 'x', 'typescript')
    expect(apiFetch).not.toHaveBeenCalled()
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    await client.reopen('w1', 'a.ts', 'y', 'typescript')
    expect(postsTo('/didOpen')).toHaveLength(2)
  })

  it('tells listeners which workspace a document opened in', async () => {
    const client = new LspClient()
    const opened = vi.fn()
    client.onDocumentOpened(opened)
    await client.documentOpen('w2', 'a.ts', () => 'x', 'typescript')
    expect(opened).toHaveBeenCalledWith('w2', 'a.ts')
  })

  it('a failed file sync is logged, never toasted: the edit itself went through', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    const client = new LspClient()
    apiFetch.mockRejectedValueOnce(new Error('lsp: didOpen: server exited'))
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    apiFetch.mockRejectedValueOnce(new Error('lsp: didSave: server exited'))
    await client.documentSave('w1', 'a.ts')
    apiFetch.mockRejectedValueOnce(new Error('lsp: didClose: server exited'))
    await client.documentClose('w1', 'a.ts')

    const actions = logged.mock.calls.map(([action]) => action as string)
    expect(actions).toEqual(Array(3).fill('Sync the file with its language server:'))
    expect(toastAdd).not.toHaveBeenCalled()
    toastAdd.mockRestore()
    logged.mockRestore()
  })
})

describe('LspClient didChange debounce and flush', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  const changes = () => apiFetch.mock.calls.filter((c) => String(c[0]).endsWith('/didChange'))

  it('coalesces a burst of edits into one didChange carrying the latest text', async () => {
    const client = new LspClient()
    await client.documentOpen('w2', 'a.ts', () => 'a', 'typescript')
    let text = 'a'
    client.scheduleChange('w2', 'a.ts', () => text)
    text = 'ab'
    client.scheduleChange('w2', 'a.ts', () => text)
    text = 'abc'
    await vi.advanceTimersByTimeAsync(1000)

    expect(changes()).toHaveLength(1)
    expect(String(changes()[0]?.[0])).toBe('/v1/threads/w2/lsp/didChange')
    expect(JSON.parse(String((changes()[0]?.[1] as RequestInit).body)).text).toBe('abc')
  })

  it('flushChange sends the pending text immediately, once', async () => {
    const client = new LspClient()
    await client.documentOpen('w1', 'a.ts', () => 'foo', 'typescript')
    client.scheduleChange('w1', 'a.ts', () => 'foo.')
    await client.flushChange('w1', 'a.ts')
    expect(changes()).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(changes()).toHaveLength(1)
  })

  it('sends nothing when the text is gone by flush time, or the document is not open', async () => {
    const client = new LspClient()
    client.scheduleChange('w1', 'closed.ts', () => 'x')
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    client.scheduleChange('w1', 'a.ts', () => null)
    await vi.advanceTimersByTimeAsync(1000)
    expect(changes()).toHaveLength(0)
  })

  it('closing a document drops its pending change', async () => {
    const client = new LspClient()
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    client.scheduleChange('w1', 'a.ts', () => 'y')
    await client.documentClose('w1', 'a.ts')
    await vi.advanceTimersByTimeAsync(1000)
    expect(changes()).toHaveLength(0)
  })
})

describe('LspClient diagnostics subscription', () => {
  it("holds a workspace's lsp scope with its first holder and delivers only its batches", () => {
    const client = new LspClient()
    const h1 = vi.fn()
    const h2 = vi.fn()
    client.onDiagnosticsUpdate('w1', h1)
    client.onDiagnosticsUpdate('w2', h2)
    expect(lspHeld()).toEqual([SCOPE_1, SCOPE_2])

    signal(SCOPE_1, { wsId: 'w1', diagnostics: [diag('src/shared.ts')] })
    expect(h1).toHaveBeenCalledWith('src/shared.ts', [diag('src/shared.ts')])
    expect(h2).not.toHaveBeenCalled()
  })

  it('replays the last batch to a late handler and clears files that lost their diagnostics', () => {
    const client = new LspClient()
    client.onDiagnosticsUpdate('w1', () => {})
    signal(SCOPE_1, { wsId: 'w1', diagnostics: [diag('a.ts')] })

    const late = vi.fn()
    client.onDiagnosticsUpdate('w1', late)
    expect(late).toHaveBeenCalledWith('a.ts', [diag('a.ts')])

    signal(SCOPE_1, { wsId: 'w1', diagnostics: [] })
    expect(late).toHaveBeenLastCalledWith('a.ts', [])
  })

  it('lets the scope go when the last handler and document of the workspace leave', async () => {
    const client = new LspClient()
    const off1 = client.onDiagnosticsUpdate('w1', () => {})
    const off2 = client.onDiagnosticsUpdate('w1', () => {})
    await client.documentOpen('w1', 'a.ts', () => 'x', 'typescript')
    client.onDiagnosticsUpdate('w2', () => {})

    off1()
    off2()
    expect(lspHeld()).toEqual([SCOPE_1, SCOPE_2])
    await client.documentClose('w1', 'a.ts')
    expect(lspHeld()).toEqual([SCOPE_2])

    client.onDiagnosticsUpdate('w1', () => {})
    expect(lspHeld()).toEqual([SCOPE_1, SCOPE_2])
  })

  it('lets the scope go when the workspace is deleted, and never holds it again', async () => {
    const client = new LspClient()
    const handler = vi.fn()
    client.onDiagnosticsUpdate('w2', handler)
    await client.documentOpen('w2', 'a.ts', () => 'x', 'typescript')
    signal(SCOPE_2, { wsId: 'w2', diagnostics: [diag('a.ts')] })

    forgetThread('w2')

    expect(lspHeld()).toEqual([])
    expect(handler).toHaveBeenLastCalledWith('a.ts', [])
    apiFetch.mockClear()
    await client.documentSave('w2', 'a.ts')
    await client.documentClose('w2', 'a.ts')
    client.onDiagnosticsUpdate('w2', () => {})
    expect(apiFetch).not.toHaveBeenCalled()
    expect(lspHeld()).toEqual([])
  })
})

describe('LspClient.request', () => {
  it("POSTs to the given workspace's owning chat", async () => {
    const range = { start: { line: 3, character: 2 }, end: { line: 3, character: 9 } }
    apiFetch.mockResolvedValue([{ filePath: 'src/lib/target.ts', range }])

    const result = await new LspClient().request('w2', 'definition', {
      path: 'src/app.ts',
      position: { line: 12, character: 4 },
    })

    expect(result).toEqual([{ filePath: 'src/lib/target.ts', range }])
    expect(posts()).toEqual(['/v1/threads/w2/lsp/definition'])
    expect((apiFetch.mock.calls[0]?.[1] as RequestInit).method).toBe('POST')
    expect(bodyOf(0)).toEqual({ path: 'src/app.ts', position: { line: 12, character: 4 } })
  })

  it('passes the abort signal through to the fetch', async () => {
    const controller = new AbortController()
    await new LspClient().request('w1', 'hover', { path: 'a.ts' }, controller.signal)
    expect((apiFetch.mock.calls[0]?.[1] as RequestInit).signal).toBe(controller.signal)
  })

  it('resolves null without a request for a key nothing lists yet', async () => {
    await expect(new LspClient().request('w3', 'hover', {})).resolves.toBeNull()
    expect(apiFetch).not.toHaveBeenCalled()
  })

  it('propagates a daemon failure so the caller can surface it', async () => {
    apiFetch.mockRejectedValue(new Error('lsp: textDocument/definition: timeout'))
    await expect(new LspClient().request('w1', 'definition', {})).rejects.toThrow('timeout')
  })

  it('reads the server status and restarts through the daemon', async () => {
    apiFetch.mockResolvedValue({ state: 'running', command: 'gopls', languageId: 'go' })
    const client = new LspClient()

    expect(await client.status('w1', 'src/main go.go')).toEqual({
      state: 'running',
      command: 'gopls',
      languageId: 'go',
    })
    expect(posts()[0]).toBe('/v1/threads/w1/lsp/status?path=src%2Fmain%20go.go')

    await client.restart('w1', 'main.go')
    expect(posts()[1]).toBe('/v1/threads/w1/lsp/restart')
    expect(bodyOf(1)).toEqual({ path: 'main.go' })
  })
})

async function synced(scope: string) {
  let stop = () => {}
  await new Promise<void>((resolve) => {
    stop = watchScope('local', scope, { synced: resolve })
  })
  stop()
}

describe('LspClient across a stream drop', () => {
  it('opens what is open, with its text now, once the stream is back, and only then', async () => {
    const client = new LspClient()
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'w-drop' })
    let text = 'a1'
    for (const path of ['a.ts', 'b.ts', 'closed.ts'])
      await client.documentOpen('w-drop', path, () => (path === 'a.ts' ? text : path), 'ts')
    await client.documentClose('w-drop', 'closed.ts')
    await synced('lsp:w-drop')
    expect(postsTo('/w-drop/lsp/didOpen')).toHaveLength(3)

    apiFetch.mockClear()
    text = 'a2'
    reconnectStream()
    await synced('lsp:w-drop')

    const mine = apiFetch.mock.calls.filter(([url]) => String(url).includes('/threads/w-drop/'))
    expect(mine.map(([url]) => url)).toEqual([
      '/v1/threads/w-drop/lsp/didOpen',
      '/v1/threads/w-drop/lsp/didOpen',
    ])
    expect(mine.map(([, init]) => JSON.parse(String((init as RequestInit).body)))).toMatchObject([
      { path: 'a.ts', text: 'a2' },
      { path: 'b.ts', text: 'b.ts' },
    ])
    forgetThread('w-drop')
  })
})

describe('LspClient on a remote host', () => {
  let n = 0
  let remoteScope = { projectId: 'p-r', repoId: 'r', wsId: 'w-remote' }
  let REMOTE_BASE = ''
  let REMOTE_SCOPE = ''
  const remoteProject = () => projectOn('p-r', 'host-1')
  const pairHost = () => pairRemoteHost('host-1')
  const removeHost = () => useHostConfigStore.getState().removeHost('host-1')

  beforeEach(() => {
    resetHostWorld()
    n += 1
    remoteScope = { ...remoteScope, wsId: `w-remote-${n}` }
    REMOTE_BASE = `crowbar://host-1/v1/threads/w-remote-${n}/lsp`
    REMOTE_SCOPE = `lsp:w-remote-${n}`
  })
  afterEach(() => {
    forgetThread(remoteScope.wsId)
    resetHostWorld()
  })

  it('defers an open made before the project list loads, sends it once the host resolves, and again with what was typed once it resolves anew', async () => {
    const client = new LspClient()
    const ws = remoteScope.wsId
    pairHost()
    knowThread(remoteScope)
    let text = 'x'

    await expect(client.documentOpen(ws, 'a.ts', () => text, 'typescript')).resolves.toBeUndefined()
    expect(() => knowThread(remoteScope)).not.toThrow()
    expect(apiFetch).not.toHaveBeenCalled()
    expect(holding('host-1', REMOTE_SCOPE)).toBe(false)

    loadProjects(remoteProject())

    expect(holding('host-1', REMOTE_SCOPE)).toBe(true)
    expect(posts()).toEqual([`${REMOTE_BASE}/didOpen`])
    knowThread(remoteScope)
    expect(postsTo('/didOpen')).toHaveLength(1)

    removeHost()
    expect(holding('host-1', REMOTE_SCOPE)).toBe(false)
    text = 'y'
    client.scheduleChange(ws, 'a.ts', () => text)
    await client.flushChange(ws, 'a.ts')
    pairHost()
    loadProjects(remoteProject())
    expect(postsTo('/didOpen')).toHaveLength(2)
    expect(bodyOf(1)).toMatchObject({ path: 'a.ts', text: 'y' })
  })

  it('answers a request or status with nothing, not a throw, until the host resolves', async () => {
    const client = new LspClient()
    const ws = remoteScope.wsId
    pairHost()
    knowThread(remoteScope)
    await expect(client.request(ws, 'hover', {})).resolves.toBeNull()
    await expect(client.status(ws, 'a.ts')).resolves.toBeNull()
    expect(apiFetch).not.toHaveBeenCalled()

    loadProjects(remoteProject())
    await client.request(ws, 'hover', {})
    expect(posts()).toEqual([`${REMOTE_BASE}/hover`])
  })
})
