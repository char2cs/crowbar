import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import {
  chatEntity,
  putEntities,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import {
  getWorkspaceScope,
  recordWorkspaceScope,
  type WorkspaceScope,
} from '@/lib/workspace/scope/workspace-scope'
import {
  chatBaseOn,
  chatTerminalsBaseForWorkspace,
  filesBaseForWorkspace,
  lspBaseForWorkspace,
  isHomeWorkspace,
} from '@/lib/workspace/scope/workspace-scope-url'
import { OwningChatNotRecordedError } from '@/lib/errors/owning-chat-not-recorded-error'
import * as urls from '@/lib/workspace/scope/workspace-scope-url'
import type { Host } from '@/features/hosts/types/host'
import type { HostedSpace } from '@/core/entities/wire/space'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

const REPO_WS = 'ws-1'
const HOME_WS = 'home-ws'
const REPO: WorkspaceScope = {
  projectId: 'p1',
  repoId: 'r1',
  wsId: REPO_WS,
  owningChatId: 'chat-1',
}
const HOME: WorkspaceScope = { projectId: 'p1', repoId: '', wsId: HOME_WS }

type Urls = typeof urls
const THROWS = 'throws'
interface Case {
  name: string
  call: (u: Urls, wsId: string) => string
  repo: string
  home: string | typeof THROWS
}
const BUILDERS: Case[] = [
  {
    name: 'terminals',
    call: (u, w) => u.terminalsBaseForWorkspace(w),
    repo: '/v1/threads/chat-1/terminals',
    home: '/v1/spaces/p1/terminals',
  },
  {
    name: 'lsp',
    call: (u, w) => u.lspBaseForWorkspace(w),
    repo: '/v1/threads/chat-1/lsp',
    home: THROWS,
  },
  {
    name: 'files',
    call: (u, w) => u.filesBaseForWorkspace(w),
    repo: '/v1/threads/chat-1/files',
    home: '/v1/spaces/p1/files',
  },
  {
    name: 'threads',
    call: (u, w) => u.threadsBaseForWorkspace(w),
    repo: '/v1/spaces/p1/threads',
    home: '/v1/spaces/p1/threads',
  },
]
const REPO_URLS: [string, (u: Urls) => string, string][] = [
  ...BUILDERS.map((b): [string, (u: Urls) => string, string] => [
    b.name,
    (u) => b.call(u, REPO_WS),
    b.repo,
  ]),
  [
    'chatTerminalsBase',
    (u) => u.chatTerminalsBaseForWorkspace(REPO_WS, 'chat-1'),
    '/v1/threads/chat-1/terminals',
  ],
]

const host = (id: string): Host => ({
  id,
  name: id,
  endpoint: `${id}.example:3737`,
  pairedFingerprint: 'SHA256:aaaa',
  clientId: `client-${id}`,
})
const project = (id: string, hostId: string): HostedSpace => ({
  id,
  name: id,
  root: `/work/${id}`,
  order: 0,
  hostId,
})
const pair = (...ids: string[]) =>
  ids.forEach((id) => useHostConfigStore.getState().addHost(host(id)))
const loadProjects = (...rows: HostedSpace[]) => seedProjects(rows)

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
  recordWorkspaceScope(REPO)
  recordWorkspaceScope(HOME)
})

afterEach(() => {
  delete (window as { __CROWBAR__?: unknown }).__CROWBAR__
  vi.resetModules()
})

describe('golden: no remote ever paired — byte-identical to the pre-host-aware builders', () => {
  it.each(BUILDERS)('$name returns the recorded bare path for a repo workspace', (b) => {
    expect(b.call(urls, REPO_WS)).toBe(b.repo)
  })

  it.each(BUILDERS)('$name for the project home', (b) => {
    if (b.home === THROWS) {
      expect(() => b.call(urls, HOME_WS)).toThrow(OwningChatNotRecordedError)
      return
    }
    expect(b.call(urls, HOME_WS)).toBe(b.home)
  })

  it('chat-id and chat+workspace builders return the recorded bare paths, ids encoded', () => {
    expect(chatTerminalsBaseForWorkspace(REPO_WS, 'sibling/1')).toBe(
      '/v1/threads/sibling%2F1/terminals',
    )
  })

  it('encodes scope ids and keeps the existing errors for an unrecorded scope', () => {
    recordWorkspaceScope({ projectId: 'p/1', repoId: 'r 1', wsId: 'w/1', owningChatId: 'c/1' })
    expect(lspBaseForWorkspace('w/1')).toBe('/v1/threads/c%2F1/lsp')
    expect(() => lspBaseForWorkspace('nope')).toThrow(OwningChatNotRecordedError)
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'no-chat' })
    expect(() => filesBaseForWorkspace('no-chat')).toThrow('no owning chat recorded')
  })

  it('isHomeWorkspace stays a plain predicate', () => {
    expect([HOME_WS, REPO_WS, 'unknown'].map(isHomeWorkspace)).toEqual([true, false, false])
  })

  it('answers local from a held local row before any remote was ever paired', () => {
    loadProjects(project('p1', 'local'))
    expect(lspBaseForWorkspace(REPO_WS)).toBe('/v1/threads/chat-1/lsp')
  })
})

describe.each([
  ['browser', ''],
  ['desktop', 'crowbar://localhost'],
])('under the %s API base', (_name, api) => {
  it('every builder is unchanged', async () => {
    vi.resetModules()
    ;(window as { __CROWBAR__?: unknown }).__CROWBAR__ = { api }
    const fresh = await import('@/lib/workspace/scope/workspace-scope-url')
    await (await import('@/features/hosts/lib/transport/install-host-hooks')).installHostHooks()
    const scopes = await import('@/lib/workspace/scope/workspace-scope')
    scopes.recordWorkspaceScope(REPO)
    scopes.recordWorkspaceScope(HOME)
    expect((await import('@/lib/api/fetch')).apiBaseFor('local')).toBe(api)
    for (const [name, call, bare] of REPO_URLS) expect([name, call(fresh)]).toEqual([name, bare])
    for (const b of BUILDERS) {
      if (b.home !== THROWS) expect([b.name, b.call(fresh, HOME_WS)]).toEqual([b.name, b.home])
    }
  })
})

describe('a remote project: every builder returns the crowbar://<host> form', () => {
  beforeEach(() => {
    pair('host-1', 'host-2')
    loadProjects(project('p1', 'host-2'), project('p-local', 'local'))
  })

  it.each(REPO_URLS)('%s', (_name, call, bare) => {
    expect(call(urls)).toBe(`crowbar://host-2${bare}`)
  })

  it.each(BUILDERS.filter((b) => b.home !== THROWS))('$name for the remote project home', (b) => {
    expect(b.call(urls, HOME_WS)).toBe(`crowbar://host-2${b.home}`)
  })

  it('stays bare for a local project while a remote is configured', () => {
    recordWorkspaceScope({
      projectId: 'p-local',
      repoId: 'r9',
      wsId: 'ws-local',
      owningChatId: 'c9',
    })
    expect(lspBaseForWorkspace('ws-local')).toBe('/v1/threads/c9/lsp')
    expect(chatTerminalsBaseForWorkspace('ws-local', 'sibling-chat')).toBe(
      '/v1/threads/sibling-chat/terminals',
    )
  })

  it('qualifies a sibling chat through the workspace it is opened in, not the chat id', () => {
    expect(chatTerminalsBaseForWorkspace(REPO_WS, 'sibling-chat')).toBe(
      'crowbar://host-2/v1/threads/sibling-chat/terminals',
    )
  })

  it('reads the host from the workspace being asked about, never from another', () => {
    recordWorkspaceScope({
      projectId: 'p-local',
      repoId: 'r9',
      wsId: 'ws-local',
      owningChatId: 'c9',
    })
    expect(lspBaseForWorkspace('ws-local')).toBe('/v1/threads/c9/lsp')
    expect(lspBaseForWorkspace(REPO_WS)).toBe('crowbar://host-2/v1/threads/chat-1/lsp')
  })

  it('never returns a path that is still bare once qualified', () => {
    for (const [, call] of REPO_URLS) expect(call(urls).startsWith('crowbar://host-2/v')).toBe(true)
  })
})

describe('hosts paired but the host cannot be determined: HostNotResolvedError, never local', () => {
  const everyBuilder = (wsId: string): [string, () => unknown][] => [
    ...BUILDERS.map((b): [string, () => unknown] => [b.name, () => b.call(urls, wsId)]),
    ['chatTerminalsBase', () => chatTerminalsBaseForWorkspace(wsId, 'chat-1')],
  ]

  it.each(everyBuilder(REPO_WS))('%s while the project list has not loaded', (_n, call) => {
    pair('host-1')
    expect(resolution(call).message).toMatch(/project list is not loaded/)
  })

  it.each(everyBuilder(REPO_WS))(
    '%s when the project row names an unconfigured host',
    (_n, call) => {
      pair('host-1')
      loadProjects(project('p1', 'host-gone'))
      expect(resolution(call).message).toMatch(/its host "host-gone" is not configured/)
    },
  )

  it.each(everyBuilder('ws-unrecorded'))(
    '%s with no scope recorded for the workspace',
    (name, call) => {
      pair('host-1')
      loadProjects(project('p1', 'host-1'))
      if (name === 'chatBase') return
      expect(resolution(call).message).toMatch(/no scope is recorded for the workspace/)
    },
  )

  it('raises the host error before the chat error: a repo workspace with no owning chat yet', () => {
    pair('host-1')
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'no-chat' })
    expect(resolution(() => lspBaseForWorkspace('no-chat')).projectId).toBe('p1')
    loadProjects(project('p1', 'host-1'))
    expect(() => lspBaseForWorkspace('no-chat')).toThrow(OwningChatNotRecordedError)
  })

  it('isHomeWorkspace never throws while the host is unresolved (it names no URL)', () => {
    pair('host-1')
    expect(isHomeWorkspace(HOME_WS)).toBe(true)
    expect(isHomeWorkspace(REPO_WS)).toBe(false)
  })

  it('recovers the moment the project row arrives', () => {
    pair('host-1')
    expect(() => lspBaseForWorkspace(REPO_WS)).toThrow(HostNotResolvedError)
    loadProjects(project('p1', 'host-1'))
    expect(lspBaseForWorkspace(REPO_WS)).toBe('crowbar://host-1/v1/threads/chat-1/lsp')
  })
})

describe('after the last host is revoked (its ids outlive its rows)', () => {
  it('every builder keeps throwing for the stale remote scope, never answering local', () => {
    pair('host-1')
    loadProjects(project('p1', 'host-1'))
    expect(lspBaseForWorkspace(REPO_WS)).toBe('crowbar://host-1/v1/threads/chat-1/lsp')

    useHostConfigStore.getState().removeHost('host-1')
    loadProjects(project('p-local', 'local'))

    for (const [, call] of REPO_URLS)
      expect(resolution(() => call(urls)).message).toMatch(/not in the project list/)
    expect(getWorkspaceScope(REPO_WS)).not.toBeNull()
  })
})

describe('chatBaseOn addresses a thread through its Space', () => {
  it('reads the Space from the held chat entity', () => {
    putEntities('chat', [chatEntity({ id: 'held', projectId: 'p-held' })])
    expect(chatBaseOn('local', 'held')).toBe('/v1/spaces/p-held/threads/held')
  })

  it('falls back to the Space of the workspace that owns the chat, ids encoded', () => {
    recordWorkspaceScope({ projectId: 'p/2', repoId: 'r1', wsId: 'ws-2', owningChatId: 'c/2' })
    expect(chatBaseOn('local', 'c/2')).toBe('/v1/spaces/p%2F2/threads/c%2F2')
  })

  it('qualifies with the given host', () => {
    expect(chatBaseOn('host-2', 'chat-1')).toBe('crowbar://host-2/v1/spaces/p1/threads/chat-1')
  })

  it('refuses a chat no entity or workspace places in a Space', () => {
    expect(() => chatBaseOn('local', 'stray')).toThrow('no space recorded for chat stray')
  })
})

const OWNED_BUILDERS = BUILDERS.filter((b) => b.name !== 'threads')

describe('chat-scoped bases (terminals, lsp, files)', () => {
  it.each(OWNED_BUILDERS)('$name names no workspace anywhere in the URL', (b) => {
    const url = b.call(urls, REPO_WS)
    expect([url.includes('/workspaces/'), url.includes(REPO_WS)]).toEqual([false, false])
  })

  it.each(OWNED_BUILDERS)('$name gives each chat sharing a worktree its own base', (b) => {
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-a', owningChatId: 'chat-a' })
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-b', owningChatId: 'chat-b' })
    expect([b.call(urls, 'ws-a'), b.call(urls, 'ws-b')]).toEqual([
      b.repo.replace('chat-1', 'chat-a'),
      b.repo.replace('chat-1', 'chat-b'),
    ])
  })

  it.each(OWNED_BUILDERS)(
    '$name throws rather than falling back when no chat owns the worktree',
    (b) => {
      recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-2' })
      expect(() => b.call(urls, 'ws-2')).toThrow(/no owning chat/)
    },
  )
})
