import { act } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import { sendAgain, sendPrompt } from '@/features/agent/stores/sending/prompt-sender'
import { removeQueued, takeOut } from '@/features/agent/stores/sending/take-back/take-back'
import { followSavedSends } from '@/features/agent/stores/sending/unanswered/unanswered'
import { ApiError } from '@/lib/errors/problem/api-error'
import * as errors from '@/lib/errors/report'

const offline = new TypeError('Failed to fetch')
const accepted = { runnerId: 'r1', terminalSessionId: 'pty1' }
let submit: MockInstance<typeof commands.submitAgentPrompt>
let reported: MockInstance<typeof errors.report>

beforeEach(() => {
  resetChatStore()
  localStorage.clear()
  submit = vi.spyOn(commands, 'submitAgentPrompt').mockResolvedValue(accepted)
  reported = vi.spyOn(errors, 'report').mockImplementation(() => {})
})

afterEach(() => vi.restoreAllMocks())

const open = () => chatStore.getState().unanswered.c1 ?? []
const openTexts = () => open().map((held) => held.text)
const sentIds = () => submit.mock.calls.map(([options]) => String(options.clientRequestId))
const flush = () => act(async () => {})

async function sendAndLose(...texts: string[]) {
  texts.forEach(() => submit.mockRejectedValueOnce(offline))
  texts.forEach((text) => sendPrompt('w1', 'c1', { text }))
  await flush()
}

describe('a message another page holds too', () => {
  const key = () => localStorage.key(0)
  const tell = (name: string | null) =>
    act(() => void window.dispatchEvent(new StorageEvent('storage', { key: name })))

  it('leaves this page when the other one took it out, and comes when it is open there', async () => {
    const stop = followSavedSends()
    seedFeed('c1', [])
    await sendAndLose('mine')
    const name = key()!
    const saved = localStorage.getItem(name)!

    localStorage.removeItem(name)
    tell(name)
    expect(openTexts()).toEqual([])

    localStorage.setItem(name, saved)
    tell(name)
    expect(openTexts()).toEqual(['mine'])
    stop()
  })
})

describe('a message nobody knows the outcome of', () => {
  it.each(['rename foo_bar_baz', '*a* ~b~ [x] `c`', 'one\n\n\ntwo'])(
    'leaves by itself when it turns out to have arrived, and the box is never touched: %s',
    async (text) => {
      seedFeed('c1', [])
      await sendAndLose(text)
      writeDraft('c1', 'typed since')
      expect(openTexts()).toEqual([text])

      seedFeed('c1', [ledger('c1').queue(sentIds()[0]!, text)])

      expect(openTexts()).toEqual([])
      expect(readDraft('c1')).toBe('typed since')
      expect(reported).not.toHaveBeenCalled()
    },
  )

  it('is not kept when its row was there before the answer was lost', async () => {
    seedFeed('c1', [])
    submit.mockImplementationOnce(async ({ clientRequestId }) => {
      seedFeed('c1', [ledger('c1').queue(clientRequestId, 'arrived')])
      throw offline
    })
    sendPrompt('w1', 'c1', { text: 'arrived' })
    await flush()
    expect(openTexts()).toEqual([])
    expect(readDraft('c1')).toBe('')
  })

  it('keeps each of two apart, and sends both again under their own ids', async () => {
    seedFeed('c1', [])
    await sendAndLose('A', 'B')
    expect(openTexts()).toEqual(['A', 'B'])

    for (const { requestId } of open()) sendAgain('c1', requestId)

    const [a, b, againA, againB] = sentIds()
    expect([againA, againB]).toEqual([a, b])
    expect(openTexts()).toEqual([])
  })

  it('is settled by an answer that says its id is used up', async () => {
    seedFeed('c1', [])
    await sendAndLose('long done')
    submit.mockRejectedValueOnce(new ApiError('settled', 409, 'request_id_conflict'))

    sendAgain('c1', sentIds()[0]!)
    await flush()

    expect(openTexts()).toEqual([])
    expect(readDraft('c1')).toBe('')
    expect(chatStore.getState().refused.c1).toBeUndefined()
  })

  it.each([
    {
      name: 'never arrived',
      error: new ApiError('unknown', 404, 'not_found'),
      back: 'mine',
      left: 0,
    },
    {
      name: 'is with the agent',
      error: new ApiError('it runs', 409, 'prompt_with_provider'),
      back: null,
      left: 0,
    },
  ])('gives its text back to edit only when it $name', async ({ error, back, left }) => {
    seedFeed('c1', [])
    await sendAndLose('mine')
    vi.spyOn(commands, 'retractPrompt').mockRejectedValue(error)

    await expect(takeOut('w1', 'c1', open()[0]!)).resolves.toBe(back)

    expect(open()).toHaveLength(left)
  })

  it('is gone once it is removed', async () => {
    seedFeed('c1', [])
    await sendAndLose('mine')
    vi.spyOn(commands, 'retractPrompt').mockRejectedValue(new ApiError('unknown', 404, 'not_found'))
    await removeQueued('w1', 'c1', open()[0]!)
    expect(openTexts()).toEqual([])
    expect(readDraft('c1')).toBe('')
  })
})
