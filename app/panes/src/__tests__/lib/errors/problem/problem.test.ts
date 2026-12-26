import { describe, expect, it } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'
import { problemOf } from '@/lib/errors/problem/problem'

const CASES: Array<[string, unknown, { code: string; message: string }]> = [
  [
    'reads the code and message an ApiError carries',
    new ApiError('held', 409, 'chat_busy'),
    { code: 'chat_busy', message: 'held' },
  ],
  [
    'an ApiError without a code takes the category of its status: not found',
    new ApiError('gone', 404),
    { code: 'not_found', message: 'gone' },
  ],
  [
    'an ApiError without a code takes the category of its status: unauthorized',
    new ApiError('no token', 401),
    { code: 'unauthorized', message: 'no token' },
  ],
  [
    'an ApiError with an unmapped status is internal',
    new ApiError('odd', 418),
    { code: 'internal', message: 'odd' },
  ],
  [
    'an Error without a code is internal and keeps its message',
    new Error('disk gone'),
    { code: 'internal', message: 'disk gone' },
  ],
  [
    'a thrown string becomes an internal problem with that text',
    'nope',
    { code: 'internal', message: 'nope' },
  ],
]

describe('problemOf', () => {
  it.each(CASES)('%s', (_name, thrown, expected) => {
    expect(problemOf(thrown)).toEqual(expected)
  })
})
