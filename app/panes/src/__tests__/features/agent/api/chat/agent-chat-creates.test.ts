import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))
vi.mock('@/lib/workspace/scope/workspace-scope', () => ({
  bindActiveWorkspaceId: () => {},
  getWorkspaceScope: (id: string) => {
    if (id === 'w1') return { projectId: 'p1', repoId: 'r1', wsId: 'w1' }
    if (id === 'ws-home') return { projectId: 'p1', repoId: '', wsId: 'ws-home' }
    return null
  },
  getOwningChatId: (id: string) => (id === 'w1' ? 'chat-w1' : null),
}))

import * as api from '@/features/agent/api/chat/agent-chat-creates'

type Born = { parentId?: string; surface?: 'terminal' }

const CREATE = { id: 'c9', opId: 'op1', wsId: 'w1', provider: 'codex' }

describe('agent-chat-creates', () => {
  beforeEach(() => apiFetch.mockReset())

  it('createChat sends the client-minted id under its operation key', async () => {
    apiFetch.mockResolvedValue({ id: 'c9' })
    await api.createChat(CREATE)
    expect(apiFetch.mock.calls[0][1]).toMatchObject({ headers: { 'Idempotency-Key': 'op1' } })
  })

  it.each<[string, Born, object]>([
    [
      'POSTs the provider and the workspaceId in the body, not just the URL',
      {},
      { id: 'c9', provider: 'codex', parentId: '', workspaceId: 'w1' },
    ],
    [
      'carries the PARENT, so the edge exists before the runner starts',
      { parentId: 'parent-chat' },
      { id: 'c9', provider: 'codex', parentId: 'parent-chat', workspaceId: 'w1' },
    ],
    [
      'carries the SURFACE the chat is born on',
      { surface: 'terminal' },
      { id: 'c9', provider: 'codex', parentId: '', workspaceId: 'w1', surface: 'terminal' },
    ],
  ])('createChat %s', async (_name, born, body) => {
    apiFetch.mockResolvedValue({ id: 'c9' })
    const id = await api.createChat({ ...CREATE, ...born })
    expect(id).toBe('c9')
    expect(apiFetch).toHaveBeenCalledTimes(1)
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({ method: 'POST', body: JSON.stringify(body) })
  })

  it('createChat omits surface entirely when none is asked for', async () => {
    apiFetch.mockResolvedValue({ id: 'c9' })
    await api.createChat(CREATE)
    const body = JSON.parse((apiFetch.mock.calls[0][1] as RequestInit).body as string)
    expect('surface' in body).toBe(false)
  })
})
