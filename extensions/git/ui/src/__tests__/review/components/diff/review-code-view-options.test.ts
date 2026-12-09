import { describe, expect, it, vi } from 'vitest'
import { MAX_MATERIALIZED_LINES } from '@/review/lib/patch-window'
import {
  REVIEW_TOKENIZE_MAX_LINE_LENGTH,
  reviewCodeViewOptions,
} from '@/review/components/diff/review-code-view-options'

describe('reviewCodeViewOptions', () => {
  it.each(['split', 'unified'] as const)('keeps the %s layout and the file loader', (diffStyle) => {
    const loadDiffFiles = vi.fn()

    const options = reviewCodeViewOptions(diffStyle, loadDiffFiles)

    expect(options.diffStyle).toBe(diffStyle)
    expect(options.loadDiffFiles).toBe(loadDiffFiles)
  })

  it('lets reviewers select lines and comment on them with sticky file headers', () => {
    const options = reviewCodeViewOptions('split', vi.fn())

    expect(options).toMatchObject({
      stickyHeaders: true,
      enableLineSelection: true,
      enableGutterUtility: true,
      tokenizeMaxLineLength: REVIEW_TOKENIZE_MAX_LINE_LENGTH,
      tokenizeMaxLength: MAX_MATERIALIZED_LINES,
    })
  })
})
