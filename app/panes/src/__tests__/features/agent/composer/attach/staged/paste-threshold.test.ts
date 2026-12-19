import { describe, expect, it } from 'vitest'
import { shouldWrapAsTextAttachment } from '@/features/agent/composer/attach/staged/paste-threshold'

const PASTE_CHAR_THRESHOLD = 400
const PASTE_LINE_THRESHOLD = 6

describe('shouldWrapAsTextAttachment', () => {
  it('stays plain text under both thresholds', () => {
    expect(shouldWrapAsTextAttachment('a short line')).toBe(false)
  })

  const lines = (count: number) => Array.from({ length: count }, () => 'x').join('\n')

  it.each([
    ['at exactly the char threshold', 'a'.repeat(PASTE_CHAR_THRESHOLD), false],
    ['past the char threshold', 'a'.repeat(PASTE_CHAR_THRESHOLD + 1), true],
    ['at exactly the line threshold', lines(PASTE_LINE_THRESHOLD), false],
    ['past the line threshold, even if short', lines(PASTE_LINE_THRESHOLD + 1), true],
  ])('%s', (_, text, wraps) => {
    expect(shouldWrapAsTextAttachment(text)).toBe(wraps)
  })
})
