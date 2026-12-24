import { beforeEach, describe, expect, it } from 'vitest'
import type { FeedFrame } from '@/features/agent/api/feed/feed-frame'
import { chatStore } from '@/features/agent/stores/chat-store'
import {
  applyFeedBatch,
  applyFeedFrame,
  dropFeed,
  failFeed,
  openFeed,
} from '@/features/agent/stores/feed/feed-folds'
import {
  keepAnswerDraft,
  readAnswerDraft,
} from '@/features/agent/composer/draft/persist/answer-draft'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { delta, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const feed = (chatId = 'chat-1') => chatStore.getState().feeds[chatId]

beforeEach(() => {
  resetChatStore()
  dropFeed('chat-1')
  localStorage.clear()
})

describe('feed folds', () => {
  it('opens a connecting feed once and keeps it on a second open', () => {
    openFeed('chat-1')
    const first = feed()
    openFeed('chat-1')
    expect(feed()).toBe(first)
    expect(first?.status).toBe('connecting')
  })

  it('applies rows live once ready, writing only when the feed changes', () => {
    openFeed('chat-1')
    const l = ledger()
    const row = l.prompt('r1', 'hi')
    applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
    applyFeedFrame('chat-1', { type: 'row', row })
    const after = chatStore.getState().feeds
    applyFeedFrame('chat-1', { type: 'row', row })
    expect(chatStore.getState().feeds).toBe(after)
    expect(feed()?.order).toEqual(['p:r1'])
  })

  const frames: [string, FeedFrame][] = [
    ['ready', { type: 'ready', epoch: 'e1' }],
    ['row', { type: 'row', row: ledger().prompt('r1', 'hi') }],
    ['delta', { type: 'delta', delta: delta('m1', 1, 'a') }],
    ['resync', { type: 'resync' }],
  ]

  it.each(frames)('keeps other chats untouched by a %s frame', (_, frame) => {
    openFeed('chat-1')
    openFeed('chat-2')
    const other = feed('chat-2')
    applyFeedFrame('chat-1', frame)
    expect(feed('chat-2')).toBe(other)
  })

  it('applies coalesced deltas in one write', () => {
    openFeed('chat-1')
    applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
    applyFeedBatch('chat-1', [
      { type: 'delta', delta: delta('m1', 1, 'a') },
      { type: 'delta', delta: delta('m1', 2, 'b') },
    ])
    expect(feed()?.live['answer:m1']).toBe('ab')
  })

  it('dates a streamed reply its turn ended on by that end, when no row of its own came', () => {
    openFeed('chat-1')
    const l = ledger()
    applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
    applyFeedFrame('chat-1', { type: 'row', row: l.start('turn-1') })
    applyFeedFrame('chat-1', { type: 'delta', delta: delta('m1', 1, 'Mountains rise') })
    const end = l.end('turn-1', 'interrupted')
    applyFeedFrame('chat-1', { type: 'row', row: end })
    const reply = feed()?.items.get('m:turn-1:m1')
    expect(reply).toMatchObject({ text: 'Mountains rise', settled: true, at: end.at })
  })

  it('records a failure and drops the feed', () => {
    openFeed('chat-1')
    failFeed('chat-1', 'refused')
    expect(feed()).toMatchObject({ status: 'error', error: 'refused' })
    dropFeed('chat-1')
    expect(chatStore.getState().feeds).toEqual({})
  })

  it.each(['replayed', 'live', 'batched'])(
    'removes the draft answer of a question settled in a %s row',
    (path) => {
      const settled = { chatId: 'chat-1', choiceId: 'k1' }
      const open = { chatId: 'chat-1', choiceId: 'k2' }
      keepAnswerDraft(settled, { step: 1 })
      keepAnswerDraft(open, { step: 2 })
      const l = ledger()
      const rows = [l.ask('k1'), l.ask('k2'), l.answer('k1', 'y')]
      openFeed('chat-1')
      if (path !== 'replayed') applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })

      if (path === 'batched') {
        applyFeedBatch(
          'chat-1',
          rows.map((row) => ({ type: 'row', row })),
        )
      }
      if (path !== 'batched') rows.forEach((row) => applyFeedFrame('chat-1', { type: 'row', row }))
      if (path === 'replayed') applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })

      expect(readAnswerDraft(settled)).toEqual({})
      expect(readAnswerDraft(open)).toEqual({ step: 2 })
    },
  )

  it('folds a 30000-row replay into one publish, well inside a backstop', () => {
    openFeed('chat-1')
    const rows = replay(30_000)
    let publishes = 0
    const unsubscribe = chatStore.subscribe(() => void (publishes += 1))
    const started = performance.now()
    for (const row of rows) applyFeedFrame('chat-1', { type: 'row', row })
    applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
    const took = performance.now() - started
    unsubscribe()

    expect(publishes).toBe(1)
    expect(feed()?.order).toHaveLength(15_000)
    expect(feed()?.unsettled).toEqual({})
    expect(took).toBeLessThan(5_000)
  })
})

function replay(count: number) {
  const l = ledger()
  return Array.from({ length: Math.floor(count / 6) }, (_, i) => [
    l.prompt(`r${i}`, `prompt ${i}`),
    l.start(`turn-${i}`, `r${i}`),
    l.tool(`turn-${i}`, `tool-${i}`, 'pre'),
    l.tool(`turn-${i}`, `tool-${i}`, 'post'),
    l.text(`turn-${i}`, `m${i}`, 0, `reply ${i}`, true),
    l.end(`turn-${i}`),
  ]).flat()
}
