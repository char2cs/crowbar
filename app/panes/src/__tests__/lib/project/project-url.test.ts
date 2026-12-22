import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import { projectAssetURL, projectBase } from '@/lib/project/project-url'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { recordWorkspaceScope, type WorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import * as api from '@/lib/project/api'
import { apiUrl } from '@/lib/api/fetch'
import type { Host } from '@/features/hosts/types/host'
import type { Project } from '@/lib/project/project'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

const P = 'p1'
const R = 'r1'
const W = 'ws-1'
const C = 'c1'
const SCOPE: WorkspaceScope = { projectId: P, repoId: R, wsId: W, owningChatId: C }

const host = (id: string): Host => ({
  id,
  name: id,
  endpoint: `${id}.example:3737`,
  pairedFingerprint: 'SHA256:aaaa',
  clientId: `client-${id}`,
})
const project = (id: string, hostId: string): Project => ({
  id,
  name: id,
  path: `/work/${id}`,
  lastActivity: new Date(0),
  hostId,
})
const pair = (...ids: string[]) =>
  ids.forEach((id) => useHostConfigStore.getState().addHost(host(id)))
const loadProjects = (...rows: Project[]) => seedProjects(rows)

function resolution(call: () => unknown): HostNotResolvedError {
  try {
    call()
  } catch (err) {
    expect(err).toBeInstanceOf(HostNotResolvedError)
    return err as HostNotResolvedError
  }
  throw new Error('expected HostNotResolvedError, the builder returned')
}

beforeEach(() => {
  useHostConfigStore.setState({ hosts: [], remoteEverPaired: false })
  resetEntities()
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope(SCOPE)
})

afterEach(() => {
  delete (window as { __CROWBAR__?: unknown; __TAURI_INTERNALS__?: unknown }).__CROWBAR__
  delete (window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('golden: no remote ever paired — the bare strings the literals produced', () => {
  it('projectBase', () => {
    expect(projectBase(P)).toBe('/v1/spaces/p1')
  })

  it('encodes the ids it embeds, as the workspace builders do', () => {
    expect(projectBase('p/1')).toBe('/v1/spaces/p%2F1')
  })

  it('does not consult the project list before it loads, even with a local row held', () => {
    loadProjects(project(P, 'local'))
    expect(projectBase(P)).toBe('/v1/spaces/p1')
  })

  it('projectAssetURL resolves a DTO icon path against the local daemon, as assetURL did', () => {
    expect(projectAssetURL(P, '/v1/spaces/p1/icon?v=2')).toBe(apiUrl('/v1/spaces/p1/icon?v=2'))
  })
})

describe('a remote project', () => {
  beforeEach(() => {
    ;(window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__ = {}
    pair('host-1', 'host-2')
    loadProjects(project(P, 'host-2'), project('p-local', 'local'))
  })

  it('qualifies both builders with the project’s own host', () => {
    expect(projectBase(P)).toBe('crowbar://host-2/v1/spaces/p1')
  })

  it('stays bare for a local project while a remote is configured', () => {
    expect(projectBase('p-local')).toBe('/v1/spaces/p-local')
  })

  it('projectAssetURL resolves a DTO icon path against the project’s host, never local', () => {
    expect(projectAssetURL(P, '/v1/spaces/p1/icon?v=2')).toBe(
      'crowbar://host-2/v1/spaces/p1/icon?v=2',
    )
    expect(projectAssetURL('p-local', '/v1/spaces/p-local/icon')).toBe(
      apiUrl('/v1/spaces/p-local/icon'),
    )
  })
})

describe('hosts paired but the host cannot be determined: HostNotResolvedError, never local', () => {
  const everyBuilder: [string, () => unknown][] = [
    ['projectBase', () => projectBase(P)],
    ['projectAssetURL', () => projectAssetURL(P, '/v1/spaces/p1/icon')],
  ]

  it.each(everyBuilder)('%s while the project list has not loaded', (_n, call) => {
    pair('host-1')
    expect(resolution(call).message).toMatch(/project list is not loaded/)
  })

  it.each(everyBuilder)('%s for a project the list does not hold', (_n, call) => {
    pair('host-1')
    loadProjects(project('other', 'host-1'))
    expect(resolution(call).message).toMatch(/not in the project list/)
  })

  it.each(everyBuilder)('%s when the row names an unconfigured host', (_n, call) => {
    pair('host-1')
    loadProjects(project(P, 'host-gone'))
    expect(resolution(call).message).toMatch(/its host "host-gone" is not configured/)
  })

  it('recovers the moment the project row arrives', () => {
    pair('host-1')
    expect(() => projectBase(P)).toThrow(HostNotResolvedError)
    loadProjects(project(P, 'host-1'))
    expect(projectBase(P)).toBe('crowbar://host-1/v1/spaces/p1')
  })

  it('stays unresolved after the last host is revoked (its ids outlive its rows)', () => {
    pair('host-1')
    loadProjects(project(P, 'host-1'))
    useHostConfigStore.getState().removeHost('host-1')
    loadProjects(project('p-local', 'local'))
    expect(resolution(() => projectBase(P)).message).toMatch(/not in the project list/)
  })
})

interface Mods {
  api: typeof api
}
type Call = (m: Mods) => Promise<unknown>
const CALLS: [name: string, call: Call, method: string, path: string][] = [
  ['renameProject', (m) => m.api.renameProject(P, 'n'), 'PATCH', `/v1/spaces/${P}`],
]

const fetchMock = vi.fn()
function stubFetch(): void {
  fetchMock.mockReset()
  fetchMock.mockImplementation(
    async () => new Response(JSON.stringify({ success: true, data: null }), { status: 200 }),
  )
  vi.stubGlobal('fetch', fetchMock)
}
async function requested(call: () => Promise<unknown>): Promise<[string, string]> {
  await call().catch(() => undefined)
  const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit | undefined]
  return [url, init?.method ?? 'GET']
}

describe.each([
  ['browser', ''],
  ['desktop', 'crowbar://localhost'],
])('golden: every project-scoped call under the %s API base', (_name, base) => {
  beforeEach(stubFetch)

  it.each(CALLS)('%s', async (_n, call, method, path) => {
    vi.resetModules()
    ;(window as { __CROWBAR__?: unknown }).__CROWBAR__ = { api: base }
    const mods: Mods = { api: await import('@/lib/project/api') }
    await (await import('@/features/hosts/lib/transport/install-host-hooks')).installHostHooks()
    ;(await import('@/lib/workspace/scope/workspace-scope')).recordWorkspaceScope(SCOPE)
    expect((await import('@/lib/api/fetch')).apiBaseFor('local')).toBe(base)
    expect(await requested(() => call(mods))).toEqual([`${base}${path}`, method])
  })
})

describe('a remote project: every project-scoped call lands on its own host', () => {
  const mods: Mods = { api }
  beforeEach(() => {
    stubFetch()
    ;(window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__ = {}
    pair('host-2')
    loadProjects(project(P, 'host-2'))
  })

  it.each(CALLS)('%s', async (_n, call, method, path) => {
    expect(await requested(() => call(mods))).toEqual([`crowbar://host-2${path}`, method])
  })

  it('a local project’s call stays on the local daemon while a remote is configured', async () => {
    loadProjects(project(P, 'local'), project('p2', 'host-2'))
    expect(await requested(() => api.renameProject(P, 'n'))).toEqual(['/v1/spaces/p1', 'PATCH'])
  })
})

describe('hosts paired but the project list not loaded: a rejection, no request, never local', () => {
  const mods: Mods = { api }
  beforeEach(() => {
    stubFetch()
    pair('host-2')
  })

  it.each(CALLS)('%s rejects (not a synchronous throw) and sends nothing', async (_n, call) => {
    const pending = call(mods)
    await expect(pending).rejects.toBeInstanceOf(HostNotResolvedError)
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

const CYCLE: [string, () => Promise<unknown>][] = [
  ['@/lib/project/api', () => import('@/lib/project/api')],
  ['@/lib/project/project-url', () => import('@/lib/project/project-url')],
  ['@/lib/native/tauri-runtime', () => import('@/lib/native/tauri-runtime')],
  ['@/lib/ws/socket/url', () => import('@/lib/ws/socket/url')],
]
describe.each([
  ['browser', ''],
  ['desktop', 'crowbar://localhost'],
])('under the %s API base', (_name, apiBase) => {
  it.each(CYCLE)('the builders are unchanged when %s loads first', async (_entry, load) => {
    vi.resetModules()
    ;(window as { __CROWBAR__?: unknown }).__CROWBAR__ = { api: apiBase }
    await load()
    await (await import('@/features/hosts/lib/transport/install-host-hooks')).installHostHooks()
    const urls = await import('@/lib/project/project-url')
    expect((await import('@/lib/api/fetch')).apiBaseFor('local')).toBe(apiBase)
    expect(urls.projectBase(P)).toBe('/v1/spaces/p1')
    expect(urls.projectAssetURL(P, '/v1/spaces/p1/icon')).toBe(`${apiBase}/v1/spaces/p1/icon`)
  })
})
