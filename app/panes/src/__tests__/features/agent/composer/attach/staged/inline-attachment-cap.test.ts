import { describe, expect, it } from 'vitest'
import { exceedsInlineSizeCap } from '@/features/agent/composer/attach/staged/inline-attachment-cap'

const INLINE_ATTACHMENT_MAX_BYTES = 32 * 1024

describe('exceedsInlineSizeCap', () => {
  it('is false for text well under the cap', () => {
    expect(exceedsInlineSizeCap('hello')).toBe(false)
  })

  it.each([
    ['exactly at the cap', INLINE_ATTACHMENT_MAX_BYTES, false],
    ['one byte over the cap', INLINE_ATTACHMENT_MAX_BYTES + 1, true],
  ])('is %s', (_, length, exceeds) => {
    expect(exceedsInlineSizeCap('x'.repeat(length))).toBe(exceeds)
  })

  it('measures UTF-8 bytes, not UTF-16 code units', () => {
    const charCount = Math.floor(INLINE_ATTACHMENT_MAX_BYTES / 3) + 1
    const text = '€'.repeat(charCount)
    expect(text.length).toBeLessThanOrEqual(INLINE_ATTACHMENT_MAX_BYTES)
    expect(exceedsInlineSizeCap(text)).toBe(true)
  })
})
