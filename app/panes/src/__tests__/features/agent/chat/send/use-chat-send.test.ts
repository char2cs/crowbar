import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import {
  provider,
  resetChatStore,
  setChatTerminalWait,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/chat/agent-chat'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { chatStore } from '@/features/agent/stores/chat-store'
import { useChatSend } from '@/features/agent/chat/send/use-chat-send'
import { recordCarriedPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import { ApiError } from '@/lib/errors/problem/api-error'
import { toastManager } from '@/lib/interaction/toast-manager'

const withProvider = new ApiError('agent: retract: with its provider', 409, 'prompt_with_provider')

const underWay = {
  requestId: 'r9',
  wsId: 'w1',
  text: 'first',
  state: 'sending' as const,
}

beforeEach(() => {
  resetChatStore()
  vi.spyOn(toastManager, 'add').mockReturnValue('')
})
afterEach(() => vi.restoreAllMocks())

describe('useChatSend — sending', () => {
  it.each([
    {
      name: 'a prompt the daemon carries is nothing to stop yet',
      record: () => recordCarriedPrompt('c1', 'first'),
      sending: false,
    },
    {
      name: 'a prompt the composer sent is under way',
      record: () => chatStore.setState({ outbox: { c1: [underWay] } }),
      sending: true,
    },
  ])('$name', ({ record, sending }) => {
    record()
    const send = renderHook(() => useChatSend('w1', 'c1', () => {})).result
    expect(send.current.queued).toBe(1)
    expect(send.current.sending).toBe(sending)
  })
})

describe('useChatSend — withdraw', () => {
  const held = () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('t0', 'r0'), l.end('t0')])
    seedFeed('c1', [l.prompt('r1', 'never mind')])
    return renderHook(() => useChatSend('w1', 'c1', () => {})).result
  }

  it('takes back a prompt its provider does not have yet, and stops nothing', async () => {
    vi.spyOn(commands, 'retractPrompt').mockResolvedValue({
      state: 'retracted',
      text: 'never mind',
    })
    const stop = vi.spyOn(commands, 'stopChat').mockResolvedValue()
    const send = held()

    await act(async () => expect(await send.current.withdraw()).toBe('never mind'))

    expect(stop).not.toHaveBeenCalled()
  })

  it('stops the chat when the provider already has the prompt', async () => {
    vi.spyOn(commands, 'retractPrompt').mockRejectedValue(withProvider)
    const stop = vi.spyOn(commands, 'stopChat').mockResolvedValue()
    const send = held()

    await act(async () => expect(await send.current.withdraw()).toBeNull())

    expect(stop).toHaveBeenCalledWith('w1', 'c1')
  })
})

describe('useChatSend — while a turn runs', () => {
  const MID_TURN: PromptMoment[] = ['turn', 'compaction']

  const listed = (moments: PromptMoment[]) =>
    setProviders([provider('agent', 'Agent', { promptAcceptsDuring: moments })])

  function working(moments: PromptMoment[]) {
    writeChat({ id: 'c1', activeProviderId: 'agent' })
    listed(moments)
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('t0', 'r0')])
    return vi
      .spyOn(commands, 'submitAgentPrompt')
      .mockResolvedValue({ runnerId: 'r1', terminalSessionId: 'pty1' })
  }

  async function sendTwo() {
    const send = renderHook(() => useChatSend('w1', 'c1', () => {})).result
    await act(async () => {
      send.current.send({ text: 'one' })
      send.current.send({ text: 'two' })
    })
  }

  it.each([
    {
      name: 'posts both without waiting for either row',
      moments: MID_TURN,
      posted: ['one', 'two'],
    },
    { name: 'holds both for a CLI that takes none then', moments: [], posted: [] },
  ])('$name', async ({ moments, posted }) => {
    const submit = working(moments)

    await sendTwo()

    expect(submit.mock.calls.map(([sent]) => sent.text)).toEqual(posted)
  })

  it('hands over what it held once the provider list says the CLI takes it', async () => {
    const submit = working([])
    await sendTwo()

    await act(async () => listed(MID_TURN))

    expect(submit.mock.calls.map(([sent]) => sent.text)).toEqual(['one', 'two'])
  })

  it('keeps a message while a terminal question waits, mid-turn CLI or not', async () => {
    const submit = working(MID_TURN)
    setChatTerminalWait('c1', { kind: 'trust' } as never)
    await sendTwo()
    expect(submit).not.toHaveBeenCalled()

    await act(async () => setChatTerminalWait('c1', null))

    expect(submit.mock.calls.map(([sent]) => sent.text)).toEqual(['one', 'two'])
  })
})
