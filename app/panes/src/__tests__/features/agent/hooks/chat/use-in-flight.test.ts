import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import {
  provider,
  resetChatStore,
  setChatTerminalWait,
  setProviders,
  writeChat,
} from '@/__tests__/__fixtures__/chat/agent-chat'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { useInFlight } from '@/features/agent/hooks/chat/use-in-flight'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'

const item = (requestId: string): SendingItem => ({ requestId, wsId: 'w1', text: requestId })

beforeEach(resetChatStore)

describe('useInFlight', () => {
  const MID_TURN: PromptMoment[] = ['turn']

  it.each([
    { name: 'a mid-turn CLI at work', moments: MID_TURN, busy: true, asking: false, rows: 2 },
    { name: 'a CLI at work that takes none', moments: [], busy: true, asking: false, rows: 0 },
    { name: 'a CLI at rest that takes none', moments: [], busy: false, asking: false, rows: 1 },
    { name: 'a terminal question', moments: MID_TURN, busy: false, asking: true, rows: 0 },
  ])('tells rows from messages that will wait: $name', ({ moments, busy, asking, rows }) => {
    writeChat({ id: 'c1', activeProviderId: 'agent' })
    setProviders([provider('agent', 'Agent', { promptAcceptsDuring: moments })])
    if (asking) setChatTerminalWait('c1', { kind: 'trust' } as never)
    const l = ledger('c1')
    const turn = [l.prompt('r0', 'earlier'), l.start('t0', 'r0')]
    seedFeed('c1', busy ? turn : [...turn, l.end('t0')])
    const { result } = renderHook(() => useInFlight('c1'))

    act(() => chatStore.setState({ sending: { c1: [item('a'), item('b')] } }))

    const ids = ['a', 'b']
    expect(result.current.rows.map((i) => i.requestId)).toEqual(ids.slice(0, rows))
    expect(result.current.queueing.map((i) => i.requestId)).toEqual(ids.slice(rows))
  })
})
