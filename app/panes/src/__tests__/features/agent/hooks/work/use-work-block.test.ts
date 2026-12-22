import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { useWorkBlock } from '@/features/agent/hooks/work/use-work-block'

beforeEach(resetChatStore)

const block = (members: string[], earlier?: string[], reach: 'live' | 'ledger' = 'ledger') =>
  renderHook(() => useWorkBlock('chat-1', { members, earlier }, reach)).result

describe('useWorkBlock', () => {
  it('is untouched until toggled, then open or closed', () => {
    const own = block(['t:a'])
    expect(own.current.open).toBeUndefined()
    act(() => own.current.toggle())
    expect(own.current.open).toBe(true)
    act(() => own.current.toggle())
    expect(own.current.open).toBe(false)
  })

  it.each([
    ['live', true],
    ['ledger', undefined],
  ] as const)('hands a block opened %s on to a later piece of its run: %s', (reach, expected) => {
    const first = block(['t:a'], undefined, reach)
    act(() => first.current.toggle())
    expect(block(['t:c'], ['t:a', 't:b']).current.open).toBe(expected)
  })

  it('keeps handing on after the later piece is closed from the ledger', () => {
    const first = block(['t:a'], undefined, 'live')
    act(() => first.current.toggle())
    const second = block(['t:c'], ['t:a'])
    act(() => second.current.toggle())
    expect(block(['t:e'], ['t:a', 't:c', 't:d']).current.open).toBe(false)
  })
})
