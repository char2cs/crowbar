import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { searchReviewDiff } from '@/review/api/review-window-api'
import {
  IDLE_SEARCH,
  SEARCH_DEBOUNCE_MS,
  scheduleSearch,
} from '@/review/components/diff/schedule-search'
import type { SearchState } from '@/review/components/diff/search-state'

vi.mock('@/review/api/review-window-api', () => ({ searchReviewDiff: vi.fn() }))

const searchMock = vi.mocked(searchReviewDiff)
const REQUEST = { scope: { wsId: 'ws-1' }, query: 'needle', options: { regex: true } }
const RESULT = {
  hits: [{ path: 'a.ts', side: 'new' as const, lineNumber: 1, preview: 'needle' }],
  truncated: false,
}

function track() {
  const seen = { state: IDLE_SEARCH as SearchState }
  const apply = (update: (previous: SearchState) => SearchState) => {
    seen.state = update(seen.state)
  }
  return { seen, apply }
}

beforeEach(() => {
  vi.useFakeTimers()
  searchMock.mockReset()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('scheduleSearch', () => {
  it('waits for the debounce, then searches and publishes the result', async () => {
    searchMock.mockResolvedValue(RESULT)
    const { seen, apply } = track()

    scheduleSearch(REQUEST, apply)
    await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS - 1)
    expect(searchMock).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)

    expect(searchMock).toHaveBeenCalledWith({ wsId: 'ws-1' }, 'needle', { regex: true })
    expect(seen.state).toEqual({ ...IDLE_SEARCH, result: RESULT })
  })

  it('never searches when cancelled during the debounce', async () => {
    const { apply } = track()

    scheduleSearch(REQUEST, apply)()
    await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS)

    expect(searchMock).not.toHaveBeenCalled()
  })

  it('drops the result of a search cancelled while in flight', async () => {
    searchMock.mockResolvedValue(RESULT)
    const { seen, apply } = track()

    const cancel = scheduleSearch(REQUEST, apply)
    await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS - 1)
    cancel()
    await vi.advanceTimersByTimeAsync(1)

    expect(seen.state).toEqual(IDLE_SEARCH)
  })

  it.each([
    { reason: new Error('bad pattern'), error: 'bad pattern' },
    { reason: new Error(''), error: 'Search failed' },
    { reason: 'boom', error: 'Search failed' },
  ])('publishes "$error" when the search fails with $reason', async ({ reason, error }) => {
    searchMock.mockRejectedValue(reason)
    const { seen, apply } = track()

    scheduleSearch(REQUEST, apply)
    await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS)

    expect(seen.state).toEqual({ ...IDLE_SEARCH, error })
  })
})
