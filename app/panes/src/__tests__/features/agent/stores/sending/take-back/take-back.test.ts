import { act } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { delta, ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as reads from '@/features/agent/api/chat/agent-chat-reads'
import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { sendPrompt } from '@/features/agent/stores/sending/prompt-sender'
import {
  removeQueued,
  retractNewest,
  sendHeldQueue,
  stopTurn,
  takeOut,
} from '@/features/agent/stores/sending/take-back/take-back'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame } from '@/features/agent/stores/feed/feed-folds'
import { ApiError } from '@/lib/errors/problem/api-error'
import * as errors from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import { deferred } from '@/__tests__/__fixtures__/deferred'

let submit: MockInstance<typeof commands.submitAgentPrompt>
let retract: MockInstance<typeof commands.retractPrompt>
let stop: MockInstance<typeof commands.stopChat>
let reported: MockInstance<typeof errors.report>
let toasts: MockInstance<typeof toastManager.add>
let closed: MockInstance<typeof toastManager.close>
const accepted = { runnerId: 'r1', terminalSessionId: 'pty1' }

beforeEach(() => {
  resetChatStore()
  localStorage.clear()
  submit = vi.spyOn(commands, 'submitAgentPrompt').mockResolvedValue(accepted)
  retract = vi.spyOn(commands, 'retractPrompt')
  vi.spyOn(reads, 'readPromptOutcomes').mockResolvedValue(null)
  stop = vi.spyOn(commands, 'stopChat').mockResolvedValue()
  reported = vi.spyOn(errors, 'report').mockImplementation(() => {})
  toasts = vi.spyOn(toastManager, 'add').mockReturnValue('')
  closed = vi.spyOn(toastManager, 'close').mockImplementation(() => {})
})

afterEach(() => vi.restoreAllMocks())

const sending = () => chatStore.getState().sending.c1 ?? []
const send = (text: string) => sendPrompt('w1', 'c1', { text })
const sentId = (call = 0) => String(submit.mock.calls[call]?.[0].clientRequestId)
const flush = () => act(async () => {})

function busy() {
  const l = ledger('c1')
  seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0')])
  return l
}

function streamThenInterrupt(l: ReturnType<typeof ledger>) {
  seedFeed('c1', [l.prompt(sentId(), 'streamed twice'), l.start('turn-1', sentId())])
  applyFeedFrame('c1', { type: 'delta', delta: delta('m1', 1, 'Already', { turnId: 'turn-1' }) })
  const ended = { status: 'interrupted' as const, reason: 'retracted' }
  seedFeed('c1', [l.row('turn_ended', ended, { turnId: 'turn-1' })])
  return { state: 'interrupted' as const, text: 'streamed twice' }
}

describe('taking a prompt back', () => {
  it('stops the turn without taking back a prompt the CLI already holds', async () => {
    seedFeed('c1', [busy().prompt('r1', 'then this')])
    await stopTurn('w1', 'c1')
    expect(stop).toHaveBeenCalledTimes(1)
    expect(retract).not.toHaveBeenCalled()
    expect(sending()).toEqual([])
  })

  it('symptom 5: Esc before delivery retracts and restores the draft', async () => {
    const l = ledger('c1')
    seedFeed('c1', [])
    send('take this back')
    await flush()
    seedFeed('c1', [l.prompt(sentId(), 'take this back')])
    expect(sending()).toEqual([])
    retract.mockResolvedValue({ state: 'retracted', text: 'take this back' })
    await expect(retractNewest('w1', 'c1')).resolves.toBe('take this back')
    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: sentId(), reach: 'anywhere' }),
    )
    seedFeed('c1', [l.settle(sentId(), false, 'retracted')])
    expect(chatStore.getState().feeds.c1?.order).toEqual([])
  })

  it('symptom 5: Esc while the runner is spawning retracts and restores the draft', async () => {
    const l = ledger('c1')
    seedFeed('c1', [])
    send('first words')
    await flush()
    seedFeed('c1', [
      l.row('user_message', {
        requestId: sentId(),
        text: 'first words',
        origin: 'crowbar',
        delivery: 'restart',
        runnerId: 'r-spawning',
      }),
    ])
    retract.mockResolvedValue({ state: 'retracted', text: 'first words' })
    await expect(retractNewest('w1', 'c1')).resolves.toBe('first words')
    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: sentId(), reach: 'anywhere' }),
    )
  })

  it('symptom 5: Esc after delivery with no output interrupts and restores', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'stop that'), l.start('turn-1', 'r1')])
    retract.mockResolvedValue({ state: 'interrupted', text: 'stop that' })
    await expect(retractNewest('w1', 'c1')).resolves.toBe('stop that')
    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: 'r1', reach: 'anywhere' }),
    )
    expect(stop).not.toHaveBeenCalled()
  })

  it('stops without restoring once the turn has output', async () => {
    const l = ledger('c1')
    seedFeed('c1', [
      l.prompt('r1', 'go'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, 'Working'),
    ])
    await expect(retractNewest('w1', 'c1')).resolves.toBeNull()
    expect(stop).toHaveBeenCalledWith('w1', 'c1')
    expect(retract).not.toHaveBeenCalled()
  })

  it('keeps the text off the composer when the interrupted turn spoke before the answer', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'stop that'), l.start('turn-1', 'r1')])
    retract.mockImplementation(async () => {
      seedFeed('c1', [l.text('turn-1', 'm1', 0, 'Already started')])
      return { state: 'interrupted', text: 'stop that' }
    })
    await expect(retractNewest('w1', 'c1')).resolves.toBeNull()
  })

  it('has nothing to act on in an idle chat', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'go'), l.start('turn-1', 'r1'), l.end('turn-1')])
    expect(retractNewest('w1', 'c1')).toBeNull()
  })

  it('restores the text when the retract answers retracted even though turn_started arrived', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'raced'), l.start('turn-1', 'r1')])
    retract.mockResolvedValue({ state: 'retracted', text: 'raced' })

    await expect(retractNewest('w1', 'c1')).resolves.toBe('raced')
  })

  it('keeps the prompt the provider already holds when Esc is refused', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'already gone')])
    seedFeed('c2', [ledger('c2').prompt('r2', 'still asking')])
    const answer = deferred<never>()
    retract.mockReturnValueOnce(answer.promise).mockReturnValueOnce(deferred<never>().promise)

    const taken = retractNewest('w1', 'c1')
    void retractNewest('w1', 'c2')
    expect(toasts.mock.calls.map(([toast]) => toast.type)).toEqual(['loading', 'loading'])
    answer.reject(
      new ApiError(
        'agent: retract: the prompt is already with its provider',
        409,
        'prompt_with_provider',
      ),
    )

    await expect(taken).resolves.toBeNull()
    expect(chatStore.getState().feeds.c1?.order).toEqual(['p:r1'])
    expect(closed.mock.calls).toEqual([[toasts.mock.calls[0]?.[0].id]])
    expect(toasts.mock.calls[1]?.[0].id).not.toBe(toasts.mock.calls[0]?.[0].id)
    expect(toasts.mock.calls[2]?.[0]).toEqual({
      type: 'error',
      title: 'Its provider already has this prompt',
      description: 'Stop ends its turn.',
    })
    expect(reported).not.toHaveBeenCalled()
  })

  it('says nothing when Esc lost the race to its prompt settling', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'done')])
    retract.mockImplementation(() => {
      applyFeedFrame('c1', { type: 'row', row: l.settle('r1') })
      return Promise.reject(new ApiError('prompt is settled: conflict', 409))
    })

    await expect(retractNewest('w1', 'c1')).resolves.toBeNull()

    expect(reported).not.toHaveBeenCalled()
    expect(toasts.mock.calls.map(([toast]) => toast.type)).toEqual(['loading'])
  })

  it('answers every Esc on the same in-flight send', async () => {
    seedFeed('c1', [])
    const sent = deferred<typeof accepted>()
    submit.mockReturnValueOnce(sent.promise)
    send('twice')
    retract.mockResolvedValue({ state: 'retracted', text: 'twice' })

    const first = retractNewest('w1', 'c1')
    const second = retractNewest('w1', 'c1')
    sent.resolve(accepted)

    await expect(first).resolves.toBe('twice')
    await expect(second).resolves.toBe('twice')
    expect(retract).toHaveBeenCalledTimes(1)
  })

  it('retracts the recorded prompt when Esc meets a send of uncertain outcome', async () => {
    seedFeed('c1', [])
    submit.mockRejectedValueOnce(
      new ApiError('outcome uncertain: conflict', 409, 'request_outcome_uncertain'),
    )
    send('did it go')
    await flush()
    seedFeed('c1', [ledger('c1').prompt(sentId(), 'did it go')])
    retract.mockResolvedValue({ state: 'retracted', text: 'did it go' })

    await expect(retractNewest('w1', 'c1')).resolves.toBe('did it go')
    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: sentId(), reach: 'anywhere' }),
    )
  })

  it.each<[string, string, (l: ReturnType<typeof ledger>) => unknown, (id: string) => string[]]>([
    [
      'spoke before the retract',
      'said twice',
      (l) => {
        seedFeed('c1', [
          l.prompt(sentId(), 'said twice'),
          l.start('turn-1', sentId()),
          l.text('turn-1', 'm1', 0, 'Already started'),
          l.row(
            'turn_ended',
            { status: 'interrupted' as const, reason: 'retracted' },
            { turnId: 'turn-1' },
          ),
        ])
        return { state: 'interrupted' as const, text: 'said twice' }
      },
      (id) => [`p:${id}`],
    ],
    [
      'was streaming its reply',
      'streamed twice',
      streamThenInterrupt,
      (id) => [`p:${id}`, 'm:turn-1:m1', 'k:3'],
    ],
  ])(
    'keeps the text off the composer when a send Esc raced %s',
    async (_name, text, answer, order) => {
      seedFeed('c1', [])
      const sent = deferred<typeof accepted>()
      submit.mockReturnValue(sent.promise)
      send(text)
      const l = ledger('c1')
      retract.mockImplementation(async () => answer(l) as never)

      const restored = retractNewest('w1', 'c1')
      sent.resolve(accepted)

      await expect(restored).resolves.toBeNull()
      expect(chatStore.getState().feeds.c1?.order.slice(0, order(sentId()).length)).toEqual(
        order(sentId()),
      )
    },
  )

  it('retracts after the send resolves when Esc came first', async () => {
    seedFeed('c1', [])
    const sent = deferred<typeof accepted>()
    submit.mockReturnValue(sent.promise)
    send('too fast')
    retract.mockResolvedValue({ state: 'retracted', text: 'too fast' })

    const restored = retractNewest('w1', 'c1')
    expect(retract).not.toHaveBeenCalled()
    sent.resolve(accepted)

    await expect(restored).resolves.toBe('too fast')
    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: sentId(), reach: 'anywhere' }),
    )
    expect(sending()).toEqual([])
  })

  it('leaves the text of a refused send in the composer once, Esc or not', async () => {
    seedFeed('c1', [])
    const sent = deferred<typeof accepted>()
    submit.mockReturnValue(sent.promise)
    send('lost the race')

    const restored = retractNewest('w1', 'c1')
    sent.reject(new ApiError('no such model', 400))

    await expect(restored).resolves.toBeNull()
    expect(readDraft('c1')).toBe('lost the race')
    expect(retract).not.toHaveBeenCalled()
  })
})

describe('the queue the daemon holds', () => {
  const text = 'wait your turn'
  const queued = { requestId: 'q1', text }
  const gone = new ApiError('unknown prompt: not found', 404, 'not_found')
  const offline = new TypeError('Failed to fetch')

  it.each([
    { name: 'gives its text back', answer: () => Promise.resolve(text), back: text, said: 0 },
    {
      name: 'gives nothing when another device has it',
      answer: () => Promise.reject(gone),
      back: null,
      said: 0,
    },
    {
      name: 'says it failed offline',
      answer: () => Promise.reject(offline),
      back: null,
      said: 1,
    },
  ])('$name when a message is taken out', async ({ answer, back, said }) => {
    seedFeed('c1', [busy().queue('q1', 'wait your turn')])
    retract.mockImplementation(() =>
      answer().then((taken) => ({ state: 'retracted' as const, text: taken })),
    )

    await expect(takeOut('w1', 'c1', queued)).resolves.toBe(back)

    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: 'q1', reach: 'queued' }),
    )
    expect(stop).not.toHaveBeenCalled()
    expect(reported).toHaveBeenCalledTimes(said)
  })

  it('takes one out once, however often it is pressed', async () => {
    retract.mockResolvedValue({ state: 'retracted', text: 'wait your turn' })
    await Promise.all([takeOut('w1', 'c1', queued), takeOut('w1', 'c1', queued)])
    expect(retract).toHaveBeenCalledTimes(1)
  })

  it('is sent on a tap, and says so when that fails', async () => {
    const sendQueued = vi.spyOn(commands, 'sendQueued').mockRejectedValueOnce(offline)
    await sendHeldQueue('w1', 'c1')
    expect(sendQueued).toHaveBeenCalledWith('w1', 'c1')
    expect(reported).toHaveBeenCalledTimes(1)
  })

  it('comes back to the chat first when its thread is open in the terminal', async () => {
    const calls: string[] = []
    writeChat({ id: 'c1', surface: 'terminal' })
    vi.spyOn(commands, 'switchToNative').mockImplementation(async () => void calls.push('chat'))
    vi.spyOn(commands, 'sendQueued').mockImplementation(async () => void calls.push('send'))

    await sendHeldQueue('w1', 'c1')

    expect(calls).toEqual(['chat', 'send'])
  })

  describe('when the answer to a take-back is lost', () => {
    const open = () => chatStore.getState().unanswered.c1 ?? []
    const loseTakeBack = async () => {
      const l = busy()
      seedFeed('c1', [l.queue('q1', text)])
      retract.mockRejectedValueOnce(offline)
      await takeOut('w1', 'c1', queued)
      return l
    }

    it('puts the text into the box once the feed shows it was taken out', async () => {
      const l = await loseTakeBack()
      expect(readDraft('c1')).toBe('')

      seedFeed('c1', [l.settle('q1', false, 'retracted')])
      await flush()

      expect(readDraft('c1')).toBe(text)
      expect(open()).toEqual([])
    })

    it('puts the text into the box when the feed showed it before the answer was lost', async () => {
      const l = busy()
      seedFeed('c1', [l.queue('q1', text)])
      retract.mockImplementationOnce(async () => {
        seedFeed('c1', [l.settle('q1', false, 'retracted')])
        throw offline
      })

      await takeOut('w1', 'c1', queued)
      await flush()

      expect(readDraft('c1')).toBe(text)
      expect(open()).toEqual([])
    })

    it('leaves the box alone when it went to the agent', async () => {
      const l = await loseTakeBack()

      seedFeed('c1', [l.prompt('q1', text)])
      await flush()
      expect(open()).toHaveLength(1)
      seedFeed('c1', [l.settle('q1')])
      await flush()

      expect(readDraft('c1')).toBe('')
      expect(open()).toEqual([])
    })

    it('can be asked again while it is still queued', async () => {
      await loseTakeBack()
      retract.mockResolvedValueOnce({ state: 'retracted', text })

      await expect(takeOut('w1', 'c1', queued)).resolves.toBe(text)

      expect(open()).toEqual([])
    })
  })

  it('never ends a turn from the list, and says so when the agent has it', async () => {
    seedFeed('c1', [busy().queue('q1', text)])
    retract.mockRejectedValueOnce(new ApiError('it runs', 409, 'prompt_with_provider'))

    await removeQueued('w1', 'c1', queued)

    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: 'q1', reach: 'queued' }),
    )
    expect(toasts.mock.lastCall?.[0].title).toBe('Its provider already has this prompt')
  })
})
