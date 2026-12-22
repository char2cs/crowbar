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

import { chatEntity, putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import * as api from '@/features/agent/api/chat/agent-chat-commands'
import * as providersApi from '@/features/agent/api/provider/agent-providers-api'

type SubmitArgs = Parameters<typeof api.submitAgentPrompt>[0]
type AnswerBody = Parameters<typeof api.answerChoice>[3]

const PROMPTS = '/v1/spaces/p1/threads/c1/prompts'
const PLACED_CHAT = {
  id: 'c1',
  workspaceId: 'w1',
  title: 'T',
  liveRunnerId: '',
  terminalSessionId: '',
  activeProviderId: 'provider-a',
  createdAt: '2026-01-01T00:00:00Z',
}

describe('agent-chat-commands', () => {
  beforeEach(() => apiFetch.mockReset())

  it.each<[string, SubmitArgs, object]>([
    [
      'one completed prompt with a stable client request identity',
      { wsId: 'w1', id: 'c1', text: 'Line one\nline two', clientRequestId: 'request-1' },
      { text: 'Line one\nline two', clientRequestId: 'request-1' },
    ],
    [
      'a staged model/effort onto the same prompt body, committed atomically',
      {
        wsId: 'w1',
        id: 'c1',
        text: 'go',
        clientRequestId: 'request-1',
        provider: '',
        model: 'model-b',
        effort: 'high',
      },
      { text: 'go', clientRequestId: 'request-1', provider: '', model: 'model-b', effort: 'high' },
    ],
    [
      'a staged provider onto the same prompt body, committed atomically',
      {
        wsId: 'w1',
        id: 'c1',
        text: 'go',
        clientRequestId: 'request-1',
        provider: 'provider-b',
        model: '',
        effort: '',
      },
      { text: 'go', clientRequestId: 'request-1', provider: 'provider-b', model: '', effort: '' },
    ],
  ])('submits %s', async (_name, options, body) => {
    apiFetch.mockResolvedValue({ runnerId: 'r2', terminalSessionId: 'pty2' })
    const result = await api.submitAgentPrompt(options)
    expect(result).toEqual({ runnerId: 'r2', terminalSessionId: 'pty2' })
    expect(apiFetch).toHaveBeenCalledWith(
      PROMPTS,
      expect.objectContaining({ method: 'POST', body: JSON.stringify(body) }),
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

  it.each([
    ['POSTs to /switch and returns the NEW RUNNER id', undefined, { provider: 'provider-a' }],
    [
      'names the surface the new runner starts on',
      'terminal' as const,
      { provider: 'provider-a', surface: 'terminal' },
    ],
  ])('switchProvider %s', async (_name, surface, body) => {
    apiFetch.mockResolvedValue({ id: 'r2' })
    const runnerId = await api.switchProvider('w1', 'c1', 'provider-a', surface)
    expect(runnerId).toBe('r2')
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/c1/switch')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({ method: 'POST', body: JSON.stringify(body) })
  })

  it('resumeChat POSTs to /resume and returns the id of the RUNNER now on the chat', async () => {
    apiFetch.mockResolvedValue({ id: 'r9' })
    const runnerId = await api.resumeChat('w1', 'c1')
    expect(runnerId).toBe('r9')
    expect(apiFetch.mock.calls[0]).toEqual(['/v1/spaces/p1/threads/c1/resume', { method: 'POST' }])
  })

  it('renameChat POSTs the title', async () => {
    apiFetch.mockResolvedValue(undefined)
    await api.renameChat('w1', 'c1', 'New')
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/c1/rename')
    expect(apiFetch.mock.calls[0][1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ title: 'New' }),
    })
  })

  it('listProviders GETs', async () => {
    apiFetch.mockResolvedValue([{ id: 'provider-a', displayName: 'Provider A', icon: '<svg/>' }])
    const p = await providersApi.listProviders('w1')
    expect(apiFetch.mock.calls[0][0]).toBe('/v1/spaces/p1/threads/providers')
    expect(p[0]).toMatchObject({ id: 'provider-a', displayName: 'Provider A' })
  })

  it.each<[string, string, AnswerBody, object]>([
    [
      'the picked options to the prompt’s own route',
      'k 1',
      { optionIds: ['allow'] },
      { optionIds: ['allow'] },
    ],
    [
      'every question’s picks in a single flat list',
      'k1',
      { optionIds: ['q0-answer-0', 'q1-answer-0', 'q1-answer-2', 'q2-answer-1'] },
      { optionIds: ['q0-answer-0', 'q1-answer-0', 'q1-answer-2', 'q2-answer-1'] },
    ],
    [
      'several options and a form document',
      'k1',
      { optionIds: ['answer-0', 'answer-1'], content: { name: 'crowbar' } },
      { optionIds: ['answer-0', 'answer-1'], content: { name: 'crowbar' } },
    ],
  ])('answerChoice POSTs %s', async (_name, choiceId, answer, body) => {
    apiFetch.mockResolvedValue(undefined)
    await api.answerChoice('w1', 'c1', choiceId, answer)
    expect(apiFetch).toHaveBeenCalledTimes(1)
    expect(apiFetch.mock.calls[0][0]).toBe(
      `/v1/spaces/p1/threads/c1/choices/${encodeURIComponent(choiceId)}/answer`,
    )
    expect(apiFetch.mock.calls[0][1]).toMatchObject({ method: 'POST' })
    expect(JSON.parse(apiFetch.mock.calls[0]?.[1]?.body)).toEqual(body)
  })

  describe('chat folders + placement', () => {
    it('setChatPlacement PATCHes {parentId, order} to the placement route and unwraps {chat, shifted}', async () => {
      const folder = { id: 'f1', workspaceId: 'w1', title: 'F1', parentId: '', order: 3 }
      apiFetch.mockResolvedValueOnce({ chat: PLACED_CHAT, shifted: [folder] })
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
      apiFetch.mockResolvedValueOnce({ chat: PLACED_CHAT })
      const { shifted } = await api.setChatPlacement('w1', 'c1', { parentId: '', order: 0 })
      expect(shifted).toEqual([])
    })
  })
})
