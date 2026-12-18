import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useConfirmedModel } from '@/features/agent/chat/composer/use-confirmed-model'

type Args = { key: string; live: string | null }

describe('useConfirmedModel', () => {
  it.each([
    { name: 'shows the launch model while the session is live', live: 'opus', shown: 'opus' },
    { name: 'shows nothing before any model was confirmed', live: null, shown: '' },
    { name: 'shows an empty launch model while live', live: '', shown: '' },
  ])('$name', ({ live, shown }) => {
    const { result } = renderHook(() => useConfirmedModel('c1:claude', live))
    expect(result.current).toBe(shown)
  })

  it('keeps the confirmed model after the session stops reporting one', () => {
    const { result, rerender } = renderHook(({ key, live }: Args) => useConfirmedModel(key, live), {
      initialProps: { key: 'c1:claude', live: 'opus' } as Args,
    })
    rerender({ key: 'c1:claude', live: null })
    expect(result.current).toBe('opus')
  })

  it('forgets it for another chat or provider', () => {
    const { result, rerender } = renderHook(({ key, live }: Args) => useConfirmedModel(key, live), {
      initialProps: { key: 'c1:claude', live: 'opus' } as Args,
    })
    rerender({ key: 'c1:codex', live: null })
    expect(result.current).toBe('')
  })
})
