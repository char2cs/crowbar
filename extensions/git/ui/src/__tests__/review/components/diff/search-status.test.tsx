import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { IDLE_SEARCH } from '@/review/components/diff/schedule-search'
import { SearchStatus } from '@/review/components/diff/search-status'
import type { SearchHit } from '@/review/types/search-hit'

function hits(count: number): SearchHit[] {
  return Array.from({ length: count }, (_, index) => ({
    path: 'a.ts',
    side: 'new' as const,
    lineNumber: index + 1,
    preview: '',
  }))
}

describe('SearchStatus', () => {
  it.each([
    { query: '', state: IDLE_SEARCH, text: null },
    { query: 'a', state: { ...IDLE_SEARCH, searching: true }, text: 'Searching…' },
    { query: 'a', state: IDLE_SEARCH, text: 'No matches' },
    {
      query: 'a',
      state: { ...IDLE_SEARCH, result: { hits: hits(1), truncated: false } },
      text: '1 match',
    },
    {
      query: 'a',
      state: { ...IDLE_SEARCH, result: { hits: hits(3), truncated: false } },
      text: '3 matches',
    },
    {
      query: 'a',
      state: { ...IDLE_SEARCH, result: { hits: hits(2), truncated: true } },
      text: 'Showing the first 2 matches',
    },
  ])('for "$query" with $state.result.hits.length hits says $text', ({ query, state, text }) => {
    const { container } = render(<SearchStatus query={query} state={state} />)

    expect(container.textContent).toBe(text ?? '')
  })

  it('reports a failed search as an alert', () => {
    render(<SearchStatus query="a" state={{ ...IDLE_SEARCH, error: 'Search failed' }} />)

    expect(screen.getByRole('alert').textContent).toBe('Search failed')
  })
})
