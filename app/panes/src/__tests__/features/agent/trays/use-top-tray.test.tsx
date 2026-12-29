import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed/feed-folds'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { useTopTray } from '@/features/agent/trays/use-top-tray'
import {
  provider,
  setChatTerminalWait,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/chat/agent-chat'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const push = (row: LedgerRow) => act(() => void applyFeedFrame('chat-1', { type: 'row', row }))
const item = (requestId: string, state: OutboxItem['state']): OutboxItem => ({
  requestId,
  wsId: 'ws',
  text: requestId,
  state,
})

const setOutbox = (items: OutboxItem[]) => void chatStore.setState({ outbox: { 'chat-1': items } })

beforeEach(() => {
  chatStore.setState({ feeds: {}, outbox: {} })
  openFeed('chat-1')
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
})

describe('useTopTray', () => {
  it('is empty for a quiet chat', () => {
    const { result } = renderHook(() => useTopTray('chat-1', undefined))
    expect(result.current).toEqual({ steps: null, queued: [], failed: undefined, resolved: [] })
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

  it('queues only the messages still waiting to be sent', () => {
    const { result } = renderHook(() => useTopTray('chat-1', undefined))
    act(() => setOutbox([item('q', 'queued'), item('s', 'sending'), item('f', 'failed')]))
    expect(result.current.queued.map((i) => i.requestId)).toEqual(['q'])
    expect(result.current.failed?.requestId).toBe('f')
  })

  it('leaves the opening prompt of a chat not yet followed to the transcript', () => {
    chatStore.setState({
      feeds: {},
      outbox: { 'chat-1': [item('a', 'queued'), item('b', 'queued')] },
    })
    openFeed('chat-1')

    const { result } = renderHook(() => useTopTray('chat-1', undefined))

    expect(result.current.queued.map((i) => i.requestId)).toEqual(['b'])
  })

  it.each<{
    name: string
    moments: PromptMoment[]
    acked: boolean
    wait: boolean
    queued: string[]
  }>([
    {
      name: 'a POST ahead, mid-turn CLI',
      moments: ['turn'],
      acked: false,
      wait: false,
      queued: [],
    },
    { name: 'a POST ahead, other CLI', moments: [], acked: false, wait: false, queued: ['q'] },
    { name: 'nothing in flight', moments: ['turn'], acked: true, wait: false, queued: ['q'] },
    { name: 'a terminal question', moments: ['turn'], acked: false, wait: true, queued: ['q'] },
  ])('lists as queued only what is held: $name', ({ moments, acked, wait, queued }) => {
    writeChat({ id: 'chat-1', activeProviderId: 'agent' })
    setProviders([provider('agent', 'Agent', { promptAcceptsDuring: moments })])
    if (wait) setChatTerminalWait('chat-1', { kind: 'trust' } as never)
    const { result } = renderHook(() => useTopTray('chat-1', undefined))

    act(() => setOutbox([{ ...item('s', 'sending'), acked }, item('q', 'queued')]))

    expect(result.current.queued.map((i) => i.requestId)).toEqual(queued)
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
  const queuedMessage = () => act(() => setOutbox([item('q', 'queued')]))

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
