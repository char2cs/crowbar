import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { useDisplayRows } from '@/features/agent/hooks/chat/use-chat-feed'
import { workRows } from '@/features/agent/transcript/lib/layout/work-groups'

vi.mock('@/features/agent/transcript/lib/layout/work-groups', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('@/features/agent/transcript/lib/layout/work-groups')>()
  return { ...actual, workRows: vi.fn(actual.workRows) }
})

beforeEach(resetChatStore)

describe('useDisplayRows', () => {
  it('groups a feed once for each reader, however often it renders', () => {
    const l = ledger()
    seedFeed('chat-1', [l.start('turn-1'), l.tool('turn-1', 'a', 'pre')])
    const first = renderHook(() => useDisplayRows('chat-1'))
    const second = renderHook(() => useDisplayRows('chat-1'))
    expect(second.result.current).toEqual(first.result.current)
    vi.mocked(workRows).mockClear()

    act(() => seedFeed('chat-1', [l.tool('turn-1', 'b', 'pre')]))
    const rows = first.result.current
    first.rerender()
    second.rerender()

    expect(rows[0]!.members).toEqual(['t:a', 't:b'])
    expect(first.result.current).toBe(rows)
    expect(second.result.current).toEqual(rows)
    expect(workRows).toHaveBeenCalledTimes(2)
  })

  it('regroups only for a row that changes what grouping reads', () => {
    const l = ledger()
    seedFeed('chat-1', [l.start('turn-1'), l.tool('turn-1', 'a', 'pre')])
    const read = renderHook(() => useDisplayRows('chat-1'))
    vi.mocked(workRows).mockClear()

    act(() => seedFeed('chat-1', [l.tool('turn-1', 'a', 'post')]))

    expect(workRows).not.toHaveBeenCalled()
    expect(read.result.current[0]!.members).toEqual(['t:a'])

    act(() => seedFeed('chat-1', [l.tool('turn-1', 'a', 'fail')]))

    expect(workRows).toHaveBeenCalledOnce()
    expect(read.result.current).toEqual([{ id: 't:a' }])
  })
})
