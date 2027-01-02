import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'

const apiFetch = vi.fn()
const apiFetchRaw = vi.fn()
vi.mock('@/lib/api/fetch', () => ({
  apiFetch: (...a: unknown[]) => apiFetch(...a),
  apiFetchRaw: (...a: unknown[]) => apiFetchRaw(...a),
}))

import * as api from '@/features/agent/api/chat/agent-chat-reads'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  chatEntity,
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 'p1' })])
  putEntities('thread', [threadRecord({ thread: 'w1', spaceId: 'p1' })])
})

describe('agent-chat-reads: chatBase URL shape', () => {
  it.each([
    ['builds the repo-scoped chat URL for a non-home workspace', 'w1'],
    ['keeps the home mount unchanged for a home workspace', 'p1'],
  ])('%s', (_name, wsId) => {
    expect(api.chatBase(wsId)).toBe('/v1/spaces/p1/threads')
  })
})

describe('agent-chat-reads', () => {
  beforeEach(() => {
    apiFetch.mockReset()
    resetChatStore()
    writeChat({ id: 'chat/1' })
    writeChat({ id: 'c1' })
    putEntities('thread', [threadRecord({ thread: 'w1', spaceId: 'p1' })])
  })

  it('asks what became of messages, and hears nothing from a daemon without the question', async () => {
    const told = { 'r/1': { state: 'unknown' } }
    apiFetch.mockResolvedValueOnce(told).mockRejectedValueOnce(new ApiError('no route', 404))
    await expect(api.readPromptOutcomes('w1', 'c1', ['r/1', 'r2'])).resolves.toEqual(told)
    await expect(api.readPromptOutcomes('w1', 'c1', ['r2'])).resolves.toBeNull()
    expect(apiFetch.mock.calls[0]).toEqual([
      '/v1/spaces/p1/threads/c1/prompt-outcomes?requestId=r%2F1&requestId=r2',
    ])
  })

  it('reads a payload a row names by its blob ref, and null once it is swept', async () => {
    apiFetchRaw
      .mockResolvedValueOnce(new Response('full output'))
      .mockRejectedValueOnce(new ApiError('gone', 404))
    const controller = new AbortController()
    await expect(api.readBlob('local', 'chat/1', 'sha256:ab', controller.signal)).resolves.toBe(
      'full output',
    )
    expect(apiFetchRaw).toHaveBeenCalledWith('/v1/spaces/p1/threads/chat%2F1/blobs/sha256%3Aab', {
      signal: controller.signal,
    })
    await expect(api.readBlob('local', 'c1', 'sha256:gone')).resolves.toBeNull()
  })

  it("reads a blob from its chat's host", async () => {
    putEntities('chat', [chatEntity({ id: 'c1', projectId: 'p1' })], 'host-1')
    apiFetchRaw.mockResolvedValueOnce(new Response('remote output'))
    await expect(api.readBlob('host-1', 'c1', 'sha256:ab')).resolves.toBe('remote output')
    expect(apiFetchRaw).toHaveBeenCalledWith(
      'crowbar://host-1/v1/spaces/p1/threads/c1/blobs/sha256%3Aab',
      {
        signal: undefined,
      },
    )
  })

  it('throws on a blob read that failed for any other reason', async () => {
    apiFetchRaw.mockRejectedValueOnce(new ApiError('boom', 500))
    await expect(api.readBlob('local', 'c1', 'sha256:ab')).rejects.toThrow('boom')
  })

  it('loads a cancellable slash catalog with no read retry/cache layer', async () => {
    const controller = new AbortController()
    apiFetch.mockResolvedValue({
      providerId: 'claude',
      completeness: 'plugin_only',
      items: [],
      warnings: ['one plugin failed'],
    })
    const catalog = await api.getSlashCatalog('w1', 'c1', controller.signal)
    expect(catalog.warnings).toEqual(['one plugin failed'])
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/slash-catalog',
      { signal: controller.signal },
      { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 },
    )
  })

  it('asks for the commands of a place and a provider, naming no thread', async () => {
    const controller = new AbortController()
    apiFetch.mockResolvedValueOnce({ providerId: 'agent a', completeness: 'declared' })
    const catalog = await api.getPlaceSlashCatalog('p1', 'agent a', controller.signal)
    expect(catalog).toMatchObject({ completeness: 'declared', items: [], warnings: [] })
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/slash-catalog?provider=agent%20a',
      { signal: controller.signal },
      { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 },
    )
  })
})
