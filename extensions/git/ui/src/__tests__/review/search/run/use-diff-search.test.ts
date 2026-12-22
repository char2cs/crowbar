import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { searchReviewDiff } from '@/review/gitcall/review-window-api'
import { SEARCH_DEBOUNCE_MS } from '@/review/search/run/schedule-search'
import { useDiffSearch } from '@/review/search/run/use-diff-search'
import type { SearchHit } from '@/review/search/model/search-hit'

vi.mock('@/review/gitcall/review-window-api', () => ({ searchReviewDiff: vi.fn() }))

const searchMock = vi.mocked(searchReviewDiff)

const HITS: SearchHit[] = [
  { path: 'a.ts', side: 'new', lineNumber: 1, preview: 'one' },
  { path: 'b.ts', side: 'old', lineNumber: 2, preview: 'two' },
  { path: 'c.ts', side: 'new', lineNumber: 3, preview: 'three' },
]

async function typeQuery(query: string, hook: ReturnType<typeof setup>['hook']): Promise<void> {
  act(() => hook.result.current.setQuery(query))
  await act(() => vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS))
}

function setup() {
  const onSelectHit = vi.fn()
  const hook = renderHook(() => useDiffSearch({ wsId: 'ws-1' }, 50, onSelectHit))
  return { onSelectHit, hook }
}

beforeEach(() => {
  vi.useFakeTimers()
  searchMock.mockReset()
  searchMock.mockResolvedValue({ hits: HITS, truncated: false })
})

afterEach(() => {
  vi.useRealTimers()
})

describe('useDiffSearch', () => {
  it('searches the typed query after the debounce with the toggles and limit', async () => {
    const { hook } = setup()

    await typeQuery('needle', hook)
    act(() => hook.result.current.toggle('regex'))
    await act(() => vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS))

    expect(hook.result.current.hits).toEqual(HITS)
    expect(searchMock).toHaveBeenLastCalledWith({ wsId: 'ws-1', commit: undefined }, 'needle', {
      regex: true,
      caseSensitive: false,
      limit: 50,
    })
  })

  it('clears the hits when the query is emptied', async () => {
    const { hook } = setup()
    await typeQuery('needle', hook)

    await typeQuery('', hook)

    expect(hook.result.current.hits).toEqual([])
  })

  it.each([
    { steps: [1], active: 0 },
    { steps: [1, 1, 1], active: 2 },
    { steps: [1, 1, 1, 1], active: 0 },
    { steps: [-1], active: 2 },
  ] as const)('moving $steps lands on hit $active', async ({ steps, active }) => {
    const { hook, onSelectHit } = setup()
    await typeQuery('needle', hook)

    steps.forEach((step) => act(() => hook.result.current.move(step)))

    expect(hook.result.current.state.activeIndex).toBe(active)
    expect(onSelectHit).toHaveBeenLastCalledWith(HITS[active])
  })

  it('does not move without hits', () => {
    const { hook, onSelectHit } = setup()

    act(() => hook.result.current.move(1))

    expect(onSelectHit).not.toHaveBeenCalled()
  })
})
