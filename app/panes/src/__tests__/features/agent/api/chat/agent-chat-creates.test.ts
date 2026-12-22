import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))

import * as api from '@/features/agent/api/chat/agent-chat-creates'

type Born = { folderId?: string; parentThreadId?: string; surface?: 'terminal' }

const CREATE = { id: 'c9', opId: 'op1', wsId: 'w1', provider: 'codex' }

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 'p1' })])
  putEntities('thread', [threadRecord({ thread: 'w1', spaceId: 'p1' })])
})

describe('agent-chat-creates', () => {
  beforeEach(() => apiFetch.mockReset())

  it('createChat sends the client-minted id under its operation key', async () => {
    apiFetch.mockResolvedValue({ id: 'c9' })
    await api.createChat(CREATE)
    expect(apiFetch.mock.calls[0][1]).toMatchObject({ headers: { 'Idempotency-Key': 'op1' } })
  })

  it.each<[string, Born, object]>([
    [
      'POSTs the id, provider and no place for a thread at the Space root',
      {},
      { id: 'c9', provider: 'codex', folder: '', parentThreadId: '' },
    ],
    [
      'carries the folder and parent thread, so the thread is filed before the runner starts',
      { folderId: 'f1', parentThreadId: 't1' },
      { id: 'c9', provider: 'codex', folder: 'f1', parentThreadId: 't1' },
    ],
    [
      'carries the SURFACE the chat is born on',
      { surface: 'terminal' },
      { id: 'c9', provider: 'codex', folder: '', parentThreadId: '', surface: 'terminal' },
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
