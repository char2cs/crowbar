import { describe, expect, it } from 'vitest'
import { matchesSearchQuery, scoreSearchQuery } from '@/lib/search/search-match'

describe('matchesSearchQuery', () => {
  it.each([
    ['', ['anything'], true],
    ['  ', ['anything'], true],
    ['cafe', ['Café Latte'], true],
    ['my file', ['my-file.ts'], true],
    ['myfile', ['my file'], true],
    ['zzz', ['alpha', 'beta'], false],
  ])('matchesSearchQuery(%j, %j)', (query, candidates, expected) => {
    expect(matchesSearchQuery(query, candidates)).toBe(expected)
  })
})

describe('scoreSearchQuery', () => {
  it.each([
    ['', [{ value: 'a' }], 0],
    ['a', [{ value: 'a' }, { value: 'ab', weight: 3 }], 4],
    ['a b', [{ value: 'a b', weight: 2 }], 4],
    ['a zzz', [{ value: 'a' }], 0],
    ['a', [{ value: 'a', weight: 0 }], 0],
    ['a', [{ value: 'b' }], 0],
  ])('scoreSearchQuery(%j, %j)', (query, fields, expected) => {
    expect(scoreSearchQuery(query, fields)).toBe(expected)
  })
})
