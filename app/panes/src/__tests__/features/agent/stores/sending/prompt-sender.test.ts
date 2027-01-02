import { act } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as hosts from '@/lib/host/host-resolve'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import {
  dismissRefusal,
  dropCarriedPrompt,
  recordCarriedPrompt,
  retryPrompt,
  sendPrompt,
} from '@/features/agent/stores/sending/prompt-sender'
import { chatStore } from '@/features/agent/stores/chat-store'
import { dropFeed } from '@/features/agent/stores/feed/feed-folds'
import { ApiError } from '@/lib/errors/problem/api-error'
import * as errors from '@/lib/errors/report'
import { readSelect, selectAgentChat } from '@/core/entities/selection/select'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

let submit: MockInstance<typeof commands.submitAgentPrompt>
let reported: MockInstance<typeof errors.report>
const accepted = { runnerId: 'r1', terminalSessionId: 'pty1' }

beforeEach(() => {
  resetChatStore()
  localStorage.clear()
  submit = vi.spyOn(commands, 'submitAgentPrompt').mockResolvedValue(accepted)
  reported = vi.spyOn(errors, 'report').mockImplementation(() => {})
})

afterEach(() => vi.restoreAllMocks())

const sending = () => chatStore.getState().sending.c1 ?? []
const refused = () => chatStore.getState().refused.c1
const send = (text: string) => sendPrompt('w1', 'c1', { text })
const sentId = (call = 0) => String(submit.mock.calls[call]?.[0].clientRequestId)
const sentTexts = () => submit.mock.calls.map(([options]) => options.text)
const flush = () => act(async () => {})

function busy() {
  const l = ledger('c1')
  seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0')])
  return l
}

describe('sending a prompt', () => {
  it.each([
    { name: 'one', texts: ['one'] },
    { name: 'three', texts: ['one', 'two', 'three'] },
  ])(
    'hands $name to the daemon at once while a turn runs, and keeps no copy',
    async ({ texts }) => {
      const l = busy()
      texts.forEach(send)
      expect(sentTexts()).toEqual(texts)
      await flush()

      seedFeed(
        'c1',
        texts.map((text, at) => l.queue(sentId(at), text)),
      )

      expect(sending()).toEqual([])
      expect(chatStore.getState().feeds.c1?.facts.queue.map((m) => m.text)).toEqual(texts)
    },
  )

  it('keeps nothing of a message the daemon took once its thread is closed', async () => {
    busy()
    send('on its own')
    dropFeed('c1')
    await flush()
    expect(sending()).toEqual([])
    expect(readDraft('c1')).toBe('')
  })

  it('commits a staged pick only once the daemon took the prompt', async () => {
    seedFeed('c1', [])
    writeChat({ id: 'c1', model: 'old', effort: 'low' })
    vi.spyOn(hosts, 'chatHostOf').mockReturnValue('local')
    sendPrompt('w1', 'c1', { text: 'go', model: 'big', effort: '' })
    expect(submit.mock.calls[0]?.[0]).toMatchObject({ provider: '', model: 'big', effort: '' })
    await flush()
    expect(readSelect((s) => selectAgentChat(s, 'c1'))).toMatchObject({ model: 'big', effort: '' })
  })
})

describe('a prompt the thread was created with', () => {
  it('is shown without being sent, until it is dropped or its row lands', async () => {
    recordCarriedPrompt('c1', 'first')
    expect(submit).not.toHaveBeenCalled()
    expect(sending().map((item) => item.text)).toEqual(['first'])
    dropCarriedPrompt('c1')
    expect(sending()).toEqual([])

    recordCarriedPrompt('c1', 'first')
    seedFeed('c1', [ledger('c1').prompt('r9', 'first')])
    expect(sending()).toEqual([])
  })
})

describe('a prompt the daemon did not take', () => {
  const code = (status: number, name: ConstructorParameters<typeof ApiError>[2]) =>
    new ApiError('said by the daemon', status, name)

  it.each([
    { name: 'the model is unknown', error: new ApiError('no such model', 400), said: 1 },
    { name: 'an older daemon is busy', error: code(409, 'chat_busy'), said: 0 },
  ])('goes back into the composer behind what was typed: $name', async ({ error, said }) => {
    busy()
    submit.mockRejectedValueOnce(error)
    send('not lost')
    writeDraft('c1', 'typed since')
    await flush()

    expect(readDraft('c1')).toBe('typed since\n\nnot lost')
    expect(refused()).toBeDefined()
    expect(sending()).toEqual([])
    expect(reported).toHaveBeenCalledTimes(said)
  })

  it.each([
    { name: 'its folder is gone', error: code(422, 'agent_not_started') },
    { name: 'its session was lost', error: code(409, 'session_lost') },
  ])('stays in the transcript when the daemon recorded it: $name', async ({ error }) => {
    seedFeed('c1', [])
    submit.mockRejectedValueOnce(error)
    send('one')
    await flush()
    expect(readDraft('c1')).toBe('')
    expect(refused()?.failure.message).toMatch(/said by the daemon/)
    expect(reported).not.toHaveBeenCalled()
  })

  it('is a new request after a clear refusal', async () => {
    seedFeed('c1', [])
    submit.mockRejectedValueOnce(new ApiError('no', 400))
    send('again')
    await flush()
    send('again')
    expect(sentId(1)).not.toBe(sentId(0))
    expect(refused()).toBeUndefined()
  })

  it('is no longer mentioned once dismissed', async () => {
    seedFeed('c1', [])
    submit.mockRejectedValueOnce(new ApiError('no', 400))
    send('one')
    await flush()
    dismissRefusal('c1')
    expect(refused()).toBeUndefined()
  })
})

describe('Retry on a refused row', () => {
  const refusedRow = () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'again'), l.settle('r1', false, 'not_acknowledged')])
  }

  it('sends it once as a new request, however often it is pressed', () => {
    refusedRow()
    retryPrompt('w1', 'c1', 'r1')
    retryPrompt('w1', 'c1', 'r1')

    expect(submit).toHaveBeenCalledTimes(1)
    expect(submit.mock.calls[0]?.[0]).toMatchObject({ text: 'again', retryOf: 'r1' })
    expect(sentId()).not.toBe('r1')
    expect(sending()).toHaveLength(1)
  })

  it('leaves the text where it is when that is refused too', async () => {
    refusedRow()
    submit.mockRejectedValueOnce(new ApiError('no such model', 400))
    retryPrompt('w1', 'c1', 'r1')
    await flush()
    expect(readDraft('c1')).toBe('')
    expect(refused()).toBeDefined()
  })

  it('keeps its request while nobody knows if it arrived', async () => {
    refusedRow()
    submit.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    retryPrompt('w1', 'c1', 'r1')
    await flush()
    retryPrompt('w1', 'c1', 'r1')

    expect(submit).toHaveBeenCalledTimes(2)
    expect(sentId(1)).toBe(sentId(0))
    expect(submit.mock.calls[1]?.[0]).toMatchObject({ text: 'again', retryOf: 'r1' })
  })
})
