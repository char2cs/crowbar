import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { searchReviewDiff } from '@/review/api/review-window-api'
import { ReviewSearchBar } from '@/review/components/diff/review-search-bar'
import { SEARCH_DEBOUNCE_MS } from '@/review/components/diff/schedule-search'

vi.mock('@/review/api/review-window-api', () => ({ searchReviewDiff: vi.fn() }))

const searchMock = vi.mocked(searchReviewDiff)

const HITS = [
  { path: 'a.ts', side: 'new' as const, lineNumber: 1, preview: 'one' },
  { path: 'b.ts', side: 'old' as const, lineNumber: 2, preview: 'two' },
]

async function search(query: string): Promise<void> {
  fireEvent.change(screen.getByRole('searchbox'), { target: { value: query } })
  await act(() => vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS))
}

beforeEach(() => {
  vi.useFakeTimers()
  searchMock.mockReset()
  searchMock.mockResolvedValue({ hits: HITS, truncated: false })
})

afterEach(() => {
  vi.useRealTimers()
})

describe('ReviewSearchBar', () => {
  it('lists the matches with their count and selects one from the list', async () => {
    const onSelectHit = vi.fn()
    render(<ReviewSearchBar wsId="ws-1" onSelectHit={onSelectHit} />)

    await search('needle')
    fireEvent.click(screen.getByRole('button', { name: /b\.ts/ }))

    expect(screen.getByText('2 matches')).toBeTruthy()
    expect(onSelectHit).toHaveBeenCalledWith(HITS[1])
    expect(screen.getByText('2/2')).toBeTruthy()
  })

  it.each([
    { name: 'Enter', event: { key: 'Enter' }, selected: [HITS[0]], closed: 0 },
    {
      name: 'Shift+Enter',
      event: { key: 'Enter', shiftKey: true },
      selected: [HITS[1]],
      closed: 0,
    },
    { name: 'Escape', event: { key: 'Escape' }, selected: [], closed: 1 },
  ])(
    '$name on the search box selects $selected.length and closes $closed',
    async ({ event, selected, closed }) => {
      const onSelectHit = vi.fn()
      const onClose = vi.fn()
      render(<ReviewSearchBar wsId="ws-1" onSelectHit={onSelectHit} onClose={onClose} />)
      await search('needle')

      fireEvent.keyDown(screen.getByRole('searchbox'), event)

      expect(onSelectHit.mock.calls).toEqual(selected.map((hit) => [hit]))
      expect(onClose).toHaveBeenCalledTimes(closed)
    },
  )

  it('reports a failing search', async () => {
    searchMock.mockRejectedValue(new Error('bad pattern'))
    render(<ReviewSearchBar wsId="ws-1" onSelectHit={vi.fn()} />)

    await search('(')

    expect(screen.getByRole('alert').textContent).toBe('bad pattern')
  })
})
