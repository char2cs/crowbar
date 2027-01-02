import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { askItem } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { refusal } from '@/features/agent/stores/sending/sending'
import * as threads from '@/components/layout/draft/draft-thread'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatState } from '@/features/agent/chat/chat-state'
import { missingAgentNote, useChatInput } from '@/features/agent/chat/input/use-chat-input'

const provider = (over: Record<string, unknown>) => ({ id: 'claude', ...over })

const propsOf = (over: Record<string, unknown>) =>
  ({ provider: '', providers: [], ...over }) as unknown as AgentChatViewProps

afterEach(() => vi.restoreAllMocks())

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

const permission = (id: string) =>
  askItem({
    id,
    kind: 'tool_permission',
    answerable: true,
    options: [
      { id: 'yes', label: 'Allow', kind: 'allow' },
      { id: 'no', label: 'Deny', kind: 'deny' },
    ],
  })

function setup(
  over: Record<string, unknown>,
  send: { ok: boolean; error?: string },
  asks: AskItem[] = [],
  unsentFiles?: DraftFile[],
) {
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
    feed: { facts: { working: false, asks }, unsentFiles },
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

  it('keeps a message that mentions a removed thread, and says which', () => {
    resetHostWorld()
    seedHomeTree('p1', { chats: [{ id: 'ws', title: 'This', order: 0, repoId: '' }] })
    const t = setup({}, { ok: true })
    t.send('see [Ledger](chats/gone)')
    expect(t.composer.setError).toHaveBeenCalledWith(
      expect.stringContaining('“Ledger” was removed'),
    )
    expect(t.prompts.send).not.toHaveBeenCalled()
    expect(t.composer.clear).not.toHaveBeenCalled()
  })

  it('keeps the message while a file of it is not sent, and sends the file again', () => {
    const again = vi.spyOn(threads, 'finishUnsentFiles').mockResolvedValue()
    const refuse = vi.spyOn(commands, 'answerChoice')
    const t = setup({}, { ok: true }, [permission('a1')], [new File(['x'], 'a.txt')])
    t.send()
    expect(t.composer.setError).toHaveBeenCalledWith(expect.stringContaining('a.txt'))
    expect(again).toHaveBeenCalledWith('chat')
    expect(refuse).not.toHaveBeenCalled()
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

describe('useChatInput send while the agent asks for permission', () => {
  it('refuses every permission first, and then says what to do instead, once', async () => {
    let refused = () => {}
    const answer = vi
      .spyOn(commands, 'answerChoice')
      .mockImplementation(() => new Promise((resolve) => (refused = resolve)))
    const t = setup({}, { ok: true }, [permission('k1')])

    act(() => t.send())
    expect(answer).toHaveBeenCalledExactlyOnceWith('ws', 'chat', 'k1', { optionIds: ['no'] })
    expect(t.prompts.send).not.toHaveBeenCalled()

    await act(async () => refused())
    expect(t.prompts.send).toHaveBeenCalledOnce()
  })

  it('keeps the words when the refusal does not arrive', async () => {
    vi.spyOn(commands, 'answerChoice').mockRejectedValue(new Error('gone'))
    const t = setup({}, { ok: true }, [permission('k1')])

    await act(async () => t.send())

    expect(t.prompts.send).not.toHaveBeenCalled()
    expect(t.composer.clear).not.toHaveBeenCalled()
    expect(t.composer.setError).toHaveBeenCalledWith(expect.stringMatching(/./))
  })

  it.each([
    { name: 'the host is offline', over: { offline: true }, words: 'hello', said: OFFLINE },
    { name: 'there is no agent', over: { provider: '' }, words: 'hello', said: /No agent/ },
    { name: 'the words are too long', over: {}, words: 'x'.repeat(70_000), said: /too large/ },
    {
      name: 'a photo is still uploading',
      over: {},
      words: '![p](blob:x)',
      said: /finish uploading/,
    },
  ])('refuses nothing while $name', async ({ over, words, said }) => {
    const answer = vi.spyOn(commands, 'answerChoice').mockResolvedValue()
    const t = setup(over, { ok: false, error: refusal(words) ?? '' }, [permission('k1')])

    await act(async () => t.send(words))

    expect(answer).not.toHaveBeenCalled()
    expect(t.composer.setError).toHaveBeenCalledWith(expect.stringMatching(said))
  })
})
