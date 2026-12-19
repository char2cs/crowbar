import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatState } from '@/features/agent/chat/state/chat-state'
import { missingAgentNote, useChatInput } from '@/features/agent/chat/draft/use-chat-input'

const provider = (over: Record<string, unknown>) => ({ id: 'claude', ...over })

const propsOf = (over: Record<string, unknown>) =>
  ({ provider: '', providers: [], ...over }) as unknown as AgentChatViewProps

describe('missingAgentNote', () => {
  it.each([
    { name: 'an agent is selected', props: { provider: 'claude' }, note: undefined },
    {
      name: 'selection not known yet',
      props: { selectionKnown: false, providers: [] },
      note: undefined,
    },
    {
      name: 'no agent, one is ready',
      props: { providers: [provider({ connected: true, enabled: true })] },
      note: 'This chat has no agent yet. Pick one, then send a message to start it.',
    },
    {
      name: 'no agent, installed but disabled',
      props: { providers: [provider({ connected: true, enabled: false })] },
      note: 'No agent is installed. Add one in Settings → Agents to start this chat.',
    },
    {
      name: 'no agent, none installed',
      props: { providers: [] },
      note: 'No agent is installed. Add one in Settings → Agents to start this chat.',
    },
  ])('$name', ({ props, note }) => {
    expect(missingAgentNote(propsOf(props))).toBe(note)
  })
})

const OFFLINE = 'You are offline. Your draft is kept; reconnect to send it.'

function setup(over: Record<string, unknown>, send: { ok: boolean; error?: string }) {
  const composer = {
    read: vi.fn(() => 'hello'),
    setError: vi.fn(),
    clear: vi.fn(),
    slash: { reset: vi.fn(), open: false },
    mention: { open: false },
    putBack: vi.fn(),
  }
  const history = { reset: vi.fn() }
  const prompts = {
    send: vi.fn(() => send),
    sending: false,
    withdraw: vi.fn(),
    retract: vi.fn(),
  }
  const noteArrival = vi.fn()
  const state = {
    draft: { composer, prompts, history },
    feed: { facts: { working: false } },
    blank: { blank: false, noteArrival },
  } as unknown as ChatState
  const props = {
    wsId: 'ws',
    chatId: 'chat',
    live: true,
    provider: 'claude',
    providerId: 'codex',
    providers: [],
    model: 'opus',
    effort: 'high',
    ...over,
  } as unknown as AgentChatViewProps
  const { result } = renderHook(() => useChatInput(props, state))
  return { composer, history, prompts, noteArrival, send: result.current.send }
}

describe('useChatInput send', () => {
  it('reports a missing agent before anything else, even offline', () => {
    const t = setup({ provider: '', offline: true }, { ok: true })
    t.send()
    expect(t.composer.setError).toHaveBeenCalledWith(expect.stringContaining('No agent'))
    expect(t.prompts.send).not.toHaveBeenCalled()
  })

  it('reports offline and keeps the draft', () => {
    const t = setup({ offline: true }, { ok: true })
    t.send()
    expect(t.composer.setError).toHaveBeenCalledWith(OFFLINE)
    expect(t.prompts.send).not.toHaveBeenCalled()
    expect(t.composer.clear).not.toHaveBeenCalled()
  })

  it('shows the send failure and keeps the draft', () => {
    const t = setup({}, { ok: false, error: 'boom' })
    t.send()
    expect(t.composer.setError).toHaveBeenCalledWith('boom')
    expect(t.composer.clear).not.toHaveBeenCalled()
    expect(t.noteArrival).not.toHaveBeenCalled()
  })

  it('clears the composer, error, slash and history after a send', () => {
    const t = setup({}, { ok: true })
    t.send()
    expect(t.prompts.send).toHaveBeenCalledWith({
      text: 'hello',
      provider: 'claude',
      model: 'opus',
      effort: 'high',
    })
    expect(t.noteArrival).toHaveBeenCalled()
    expect(t.composer.clear).toHaveBeenCalled()
    expect(t.composer.setError).toHaveBeenCalledWith('')
    expect(t.composer.slash.reset).toHaveBeenCalled()
    expect(t.history.reset).toHaveBeenCalled()
  })

  it.each([
    {
      name: 'staged provider sends no override',
      over: { provider: 'codex', providerId: 'codex' },
      sent: { provider: '', model: 'opus', effort: 'high' },
    },
    {
      name: 'unknown selection sends no model or effort',
      over: { selectionKnown: false },
      sent: { provider: 'claude', model: undefined, effort: undefined },
    },
  ])('$name', ({ over, sent }) => {
    const t = setup(over, { ok: true })
    t.send('given')
    expect(t.prompts.send).toHaveBeenCalledWith({ text: 'given', ...sent })
  })
})
