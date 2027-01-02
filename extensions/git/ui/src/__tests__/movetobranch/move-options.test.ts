import { describe, expect, it } from 'vitest'
import { isMoveOptions } from '@/movetobranch/move-options'

const options = {
  inRepository: false,
  repositories: [{ key: 'repo:/web', label: 'web' }],
  changedFiles: 0,
}

describe('isMoveOptions', () => {
  it.each([
    ['the options', options, true],
    ['nothing', null, false],
    ['text', 'options', false],
    ['options without repositories', { ...options, repositories: undefined }, false],
    ['a repository without a label', { ...options, repositories: [{ key: 'a' }] }, false],
    ['a count that is text', { ...options, changedFiles: '1' }, false],
  ])('reads %s as options: %s', (_, value, read) => {
    expect(isMoveOptions(value)).toBe(read)
  })
})
