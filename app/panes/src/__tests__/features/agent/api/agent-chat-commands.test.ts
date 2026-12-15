import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))
vi.mock('@/lib/workspace-scope', () => ({
  bindActiveWorkspaceId: () => {},
  getWorkspaceScope: (id: string) => {
    if (id === 'w1') return { projectId: 'p1', repoId: 'r1', wsId: 'w1' }
    if (id === 'ws-home') return { projectId: 'p1', repoId: '', wsId: 'ws-home' }
    return null
  },
  getOwningChatId: (id: string) => (id === 'w1' ? 'chat-w1' : null),
}))

import { chatEntity, putEntities } from '@/__tests__/__fixtures__/sidebar-entities'
import * as api from '@/features/agent/api/agent-chat-commands'
import * as providersApi from '@/features/agent/api/agent-providers-api'

describe('agent-chat-commands', () => {
  beforeEach(() => apiFetch.mockReset())

  it('submits one completed prompt with a stable client request identity', async () => {
    apiFetch.mockResolvedValue({ runnerId: 'r2', terminalSessionId: 'pty2' })
    const result = await api.submitAgentPrompt('w1', 'c1', 'Line one\nline two', 'request-1')
    expect(result).toEqual({ runnerId: 'r2', terminalSessionId: 'pty2' })
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/prompts',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ text: 'Line one\nline two', clientRequestId: 'request-1' }),
      }),
    )
  })

  it('threads a staged model/effort onto the same prompt body, committed atomically', async () => {
    apiFetch.mockResolvedValue({ runnerId: 'r2', terminalSessionId: 'pty2' })
    await api.submitAgentPrompt('w1', 'c1', 'go', 'request-1', '', 'model-b', 'high')
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/prompts',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          text: 'go',
          clientRequestId: 'request-1',
          provider: '',
          model: 'model-b',
          effort: 'high',
        }),
      }),
    )
  })

  it('threads a staged provider onto the same prompt body, committed atomically', async () => {
    apiFetch.mockResolvedValue({ runnerId: 'r2', terminalSessionId: 'pty2' })
    await api.submitAgentPrompt('w1', 'c1', 'go', 'request-1', 'provider-b', '', '')
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/prompts',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          text: 'go',
          clientRequestId: 'request-1',
          provider: 'provider-b',
          model: '',
          effort: '',
        }),
      }),
    )
  })

  it('killChat POSTs to the thread route on the host it names', async () => {
    apiFetch.mockResolvedValue(undefined)
    putEntities('chat', [chatEntity({ id: 'c1', projectId: 'p1' })], 'host-1')
    await api.killChat('host-1', 'c1')
    expect(apiFetch).toHaveBeenCalledWith('crowbar://host-1/v1/spaces/p1/threads/c1/kill', {
      method: 'POST',
    })
  })

  it('switchProvider POSTs to /switch and returns the NEW RUNNER id', async () => {
    apiFetch.mockResolvedValue({ id: 'r2' })
    const runnerId = await api.switchProvider('w1', 'c1', 'provider-a')
    expect(runnerId).toBe('r2')
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/c1/switch')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ provider: 'provider-a' }),
    })
  })

  it('switchProvider names the surface the new runner starts on', async () => {
    apiFetch.mockResolvedValue({ id: 'r2' })
    await api.switchProvider('w1', 'c1', 'provider-b', 'terminal')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({
      body: JSON.stringify({ provider: 'provider-b', surface: 'terminal' }),
    })
  })

  it('resumeChat POSTs to /resume and returns the id of the RUNNER now on the chat', async () => {
    apiFetch.mockResolvedValue({ id: 'r9' })
    const runnerId = await api.resumeChat('w1', 'c1')
    expect(runnerId).toBe('r9')
    expect(apiFetch.mock.calls[0]).toEqual(['/v1/spaces/p1/threads/c1/resume', { method: 'POST' }])
  })

  it('renameChat POSTs the title; deleteChat DELETEs; listProviders GETs', async () => {
    apiFetch.mockResolvedValue(undefined)
    await api.renameChat('w1', 'c1', 'New')
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/c1/rename')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ title: 'New' }),
    })
    await api.deleteChat('w1', 'c1')
    expect(apiFetch.mock.calls[1]).toEqual(['/v1/spaces/p1/threads/c1', { method: 'DELETE' }])
    apiFetch.mockResolvedValue([{ id: 'provider-a', displayName: 'Provider A', icon: '<svg/>' }])
    const p = await providersApi.listProviders('w1')
    expect(apiFetch.mock.calls[2][0]).toBe('/v1/spaces/p1/threads/providers')
    expect(p[0]).toMatchObject({ id: 'provider-a', displayName: 'Provider A' })
  })

  it('deleteChat answers the chats its cascade took, and none for a reply without a list', async () => {
    apiFetch.mockResolvedValueOnce({ takenChatIds: ['c2', 'c3'] })
    expect(await api.deleteChat('w1', 'c1')).toEqual(['c2', 'c3'])
    for (const reply of [undefined, {}, { takenChatIds: 'c2' }, { takenChatIds: null }]) {
      apiFetch.mockResolvedValueOnce(reply)
      expect(await api.deleteChat('w1', 'c1')).toEqual([])
    }
  })

  it('answerChoice POSTs the picked options to the prompt’s own route', async () => {
    apiFetch.mockResolvedValue(undefined)

    await api.answerChoice('w1', 'c1', 'k 1', { optionIds: ['allow'] })

    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/choices/k%201/answer',
      expect.objectContaining({ method: 'POST' }),
    )
    expect(JSON.parse(apiFetch.mock.calls[0]?.[1]?.body)).toEqual({ optionIds: ['allow'] })
  })

  it('answerChoice sends every question’s picks in a single flat list', async () => {
    apiFetch.mockResolvedValue(undefined)

    await api.answerChoice('w1', 'c1', 'k1', {
      optionIds: ['q0-answer-0', 'q1-answer-0', 'q1-answer-2', 'q2-answer-1'],
    })

    expect(apiFetch).toHaveBeenCalledTimes(1)
    expect(JSON.parse(apiFetch.mock.calls[0]?.[1]?.body)).toEqual({
      optionIds: ['q0-answer-0', 'q1-answer-0', 'q1-answer-2', 'q2-answer-1'],
    })
  })

  it('answerChoice carries several options and a form document', async () => {
    apiFetch.mockResolvedValue(undefined)

    await api.answerChoice('w1', 'c1', 'k1', {
      optionIds: ['answer-0', 'answer-1'],
      content: { name: 'crowbar' },
    })

    expect(JSON.parse(apiFetch.mock.calls[0]?.[1]?.body)).toEqual({
      optionIds: ['answer-0', 'answer-1'],
      content: { name: 'crowbar' },
    })
  })

  describe('chat folders + placement', () => {
    it('setChatPlacement PATCHes {parentId, order} to the placement route and unwraps {chat, shifted}', async () => {
      apiFetch.mockResolvedValueOnce({
        chat: {
          id: 'c1',
          workspaceId: 'w1',
          title: 'T',
          liveRunnerId: '',
          terminalSessionId: '',
          activeProviderId: 'provider-a',
          createdAt: '2026-01-01T00:00:00Z',
        },
        shifted: [{ id: 'f1', workspaceId: 'w1', title: 'F1', parentId: '', order: 3 }],
      })
      const { chat, shifted } = await api.setChatPlacement('w1', 'c1', { parentId: 'f1', order: 2 })
      expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/c1/placement')
      expect(apiFetch.mock.calls[0][1]).toMatchObject({
        method: 'PATCH',
        body: JSON.stringify({ parentId: 'f1', order: 2 }),
      })
      expect(chat).toMatchObject({ id: 'c1', parentId: '', order: 0 })
      expect(shifted[0]).toMatchObject({ id: 'f1', order: 3 })
    })

    it('setChatPlacement defaults shifted to [] when the backend omits it', async () => {
      apiFetch.mockResolvedValueOnce({
        chat: {
          id: 'c1',
          workspaceId: 'w1',
          title: 'T',
          liveRunnerId: '',
          terminalSessionId: '',
          activeProviderId: 'provider-a',
          createdAt: '2026-01-01T00:00:00Z',
        },
      })
      const { shifted } = await api.setChatPlacement('w1', 'c1', { parentId: '', order: 0 })
      expect(shifted).toEqual([])
    })
  })
})
