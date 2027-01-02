import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed/feed-folds'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import { useTopTray } from '@/features/agent/trays/use-top-tray'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const push = (row: LedgerRow) => act(() => void applyFeedFrame('chat-1', { type: 'row', row }))
const item = (requestId: string): SendingItem => ({ requestId, wsId: 'ws', text: requestId })

beforeEach(() => {
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
  openFeed('chat-1')
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
})

describe('useTopTray', () => {
  it('is empty for a quiet chat', () => {
    const { result } = renderHook(() => useTopTray('chat-1', undefined))
    expect(result.current).toEqual({
      ...{ steps: null, queued: [], arriving: [], hold: null },
      ...{ isRefused: false, unanswered: [], resolved: [] },
    })
  })

  it('keeps the plan while a step is left and drops it once all are done', () => {
    const steps = [
      { id: '1', text: 'a', status: 'done' },
      { id: '2', text: 'b', status: 'pending' },
    ]
    const { result, rerender } = renderHook(({ plan }) => useTopTray('chat-1', plan), {
      initialProps: { plan: steps },
    })
    expect(result.current.steps).toBe(steps)
    rerender({ plan: steps.map((step) => ({ ...step, status: 'done' })) })
    expect(result.current.steps).toBeNull()
  })

  it('lists what the daemon queued, then what is on its way there', () => {
    const l = ledger()
    const { result } = renderHook(() => useTopTray('chat-1', undefined))
    push(l.start('turn-1'))
    push(l.queue('q', 'later'))
    act(() => chatStore.setState({ sending: { 'chat-1': [item('s')] } }))
    expect(result.current.queued.map((i) => i.requestId)).toEqual(['q'])
    expect(result.current.arriving.map((i) => i.requestId)).toEqual(['s'])
  })

  const plainAsk = (l: ReturnType<typeof ledger>) => push(l.ask('a1'))
  const toolAsk = (l: ReturnType<typeof ledger>) => {
    push(l.tool('turn-1', 't1', 'pre', 'Bash'))
    push(
      l.row(
        'ask',
        {
          ...{ askId: 'a1', event: 'permission', kind: 'tool_permission', toolName: 'Bash' },
          ...{ toolId: 't1', answerable: true, options: [{ id: 'y', kind: 'allow' }] },
        },
        { turnId: 'turn-1' },
      ),
    )
  }
  const nextPrompt = (l: ReturnType<typeof ledger>) => push(l.prompt('r2', 'and then?'))
  const queuedMessage = (l: ReturnType<typeof ledger>) => push(l.queue('q', 'later'))

  it.each([
    { name: 'is typed', ask: plainAsk, next: nextPrompt },
    { name: 'is queued', ask: plainAsk, next: queuedMessage },
    { name: 'is sent, for the asks of tool calls too', ask: toolAsk, next: nextPrompt },
  ])('holds the decided asks since the last message until the next one $name', ({ ask, next }) => {
    const l = ledger()
    const { result } = renderHook(() => useTopTray('chat-1', undefined))
    push(l.prompt('r1', 'go'))
    push(l.start('turn-1', 'r1'))
    ask(l)
    expect(result.current.resolved).toEqual([])
    push(l.answer('a1', 'y'))
    expect(result.current.resolved.map((choice) => choice.id)).toEqual(['a1'])
    next(l)
    expect(result.current.resolved).toEqual([])
  })
})
