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
import { useFollowingSend } from '@/features/agent/hooks/chat/use-following-send'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'

const item = (requestId: string, state: OutboxItem['state']): OutboxItem => ({
  requestId,
  wsId: 'w1',
  text: requestId,
  state,
})

beforeEach(resetChatStore)

describe('useFollowingSend', () => {
  it.each<{ name: string; moments: PromptMoment[]; asking: boolean; following: string[] }>([
    { name: 'a mid-turn CLI', moments: ['turn'], asking: false, following: ['q'] },
    { name: 'a CLI that takes none', moments: [], asking: false, following: [] },
    { name: 'a terminal question', moments: ['turn'], asking: true, following: [] },
  ])('lists what follows the POST in flight: $name', ({ moments, asking, following }) => {
    writeChat({ id: 'c1', activeProviderId: 'agent' })
    setProviders([provider('agent', 'Agent', { promptAcceptsDuring: moments })])
    if (asking) setChatTerminalWait('c1', { kind: 'trust' } as never)
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('t0', 'r0')])
    const { result } = renderHook(() => useFollowingSend('c1'))

    act(() => chatStore.setState({ outbox: { c1: [item('s', 'sending'), item('q', 'queued')] } }))

    expect(result.current).toEqual(following)
  })
})
