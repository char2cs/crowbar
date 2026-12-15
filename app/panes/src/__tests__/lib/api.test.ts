import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))

import {
  deleteProject,
  deleteRepo,
  getRepoPullRequests,
  importBranches,
  renameProject,
  renameRepo,
  renameWorkspaceBranch,
  setWorkspaceLock,
} from '@/lib/api'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace-scope-store'

const JSON_HEADERS = { 'Content-Type': 'application/json' }

const CASES: [name: string, call: () => Promise<unknown>, url: string, init?: object][] = [
  [
    'renameProject',
    () => renameProject('p1', 'n'),
    '/v1/spaces/p1',
    { method: 'PATCH', headers: JSON_HEADERS, body: JSON.stringify({ name: 'n' }) },
  ],
  [
    'deleteProject',
    () => deleteProject('p1', 'op-1'),
    '/v1/spaces/p1',
    { method: 'DELETE', headers: { 'Idempotency-Key': 'op-1' } },
  ],
  [
    'renameRepo',
    () => renameRepo('p1', 'r1', 'n'),
    '/v0/projects/p1/repos/r1',
    { method: 'PATCH', headers: JSON_HEADERS, body: JSON.stringify({ name: 'n' }) },
  ],
  [
    'deleteRepo',
    () => deleteRepo('p1', 'r1', 'op-2'),
    '/v0/projects/p1/repos/r1',
    { method: 'DELETE', headers: { 'Idempotency-Key': 'op-2' } },
  ],
  [
    'getRepoPullRequests',
    () => getRepoPullRequests('p1', 'r1'),
    '/v0/projects/p1/repos/r1/pull-requests',
  ],
  [
    'importBranches',
    () => importBranches('p1', 'r1', [{ name: 'b', chatId: 'c', lock: false }], 'op-3'),
    '/v0/projects/p1/repos/r1/chats/import-batch',
    {
      method: 'POST',
      headers: { ...JSON_HEADERS, 'Idempotency-Key': 'op-3' },
      body: JSON.stringify({ branches: [{ name: 'b', chatId: 'c', lock: false }] }),
    },
  ],
  [
    'setWorkspaceLock',
    () => setWorkspaceLock('ws-1', true),
    '/v0/projects/p1/repos/r1/chats/chat-1/lock',
    { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify({ locked: true }) },
  ],
  [
    'renameWorkspaceBranch',
    () => renameWorkspaceBranch('p1', 'r1', 'ws-1', 'feature'),
    '/v0/projects/p1/repos/r1/chats/chat-1/branch',
    { method: 'PATCH', headers: JSON_HEADERS, body: JSON.stringify({ branch: 'feature' }) },
  ],
]

beforeEach(() => {
  apiFetch.mockReset()
  apiFetch.mockResolvedValue(undefined)
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-1', owningChatId: 'chat-1' })
})

describe('project and repo calls', () => {
  it.each(CASES)('%s addresses its own route', async (_name, call, url, init) => {
    await call()
    const [calledUrl, calledInit] = apiFetch.mock.calls[0]
    expect(calledUrl).toBe(url)
    if (init) expect(calledInit).toEqual(init)
  })
})
