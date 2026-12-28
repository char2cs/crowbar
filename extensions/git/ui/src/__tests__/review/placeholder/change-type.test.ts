import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { LONG } from '@/__tests__/__fixtures__/long-file'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { changeTypeOf } from '@/review/placeholder/change-type'

const [PART] = LONG.parts ?? []

describe('changeTypeOf', () => {
  it.each([
    { status: 'modified', whole: 'change', part: 'rename-pure' },
    { status: 'renamed', whole: 'rename-changed', part: 'rename-pure' },
    { status: 'added', whole: 'new', part: 'new' },
    { status: 'untracked', whole: 'new', part: 'new' },
    { status: 'deleted', whole: 'deleted', part: 'deleted' },
  ] as const)('of a $status file is $whole, of its parts $part', ({ status, whole, part }) => {
    expect(changeTypeOf(onePiece(listed('a.ts', { status })))).toBe(whole)
    expect(changeTypeOf(partPiece(PART, 2, { status }))).toBe(part)
  })
})
