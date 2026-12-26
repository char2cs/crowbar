import { describe, expect, it } from 'vitest'
import { fuzzyScore } from '@/features/agent/controls/model/agent-selection-search'

describe('fuzzyScore', () => {
  it.each([
    { name: 'matches everything for an empty query', query: '', text: 'opus', matches: true },
    { name: 'matches letters in order', query: 'ops', text: 'opus', matches: true },
    { name: 'ignores case', query: 'OPUS', text: 'opus', matches: true },
    { name: 'rejects letters out of order', query: 'spo', text: 'opus', matches: false },
    { name: 'rejects a letter that is missing', query: 'opz', text: 'opus', matches: false },
  ])('$name', ({ query, text, matches }) => {
    expect(fuzzyScore(query, text) > 0).toBe(matches)
  })

  it('ranks a run of consecutive letters above scattered ones', () => {
    expect(fuzzyScore('son', 'sonnet')).toBeGreaterThan(fuzzyScore('son', 's-o-n-net'))
  })
})
