import { describe, expect, it, vi } from 'vitest'
import { MAX_MATERIALIZED_LINES } from '@/review/window/plan/patch-window'
import {
  REVIEW_TOKENIZE_MAX_LINE_LENGTH,
  reviewCodeViewOptions,
} from '@/review/code/review-code-view-options'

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

  it('puts the added lines of a file header before the removed ones', () => {
    const { unsafeCSS } = reviewCodeViewOptions('split', vi.fn())

    expect(unsafeCSS).toMatch(/\[data-additions-count\]\s*\{\s*order: -1;/)
  })

  it('lets the label of a hidden-lines row shrink with its column', () => {
    const { unsafeCSS } = reviewCodeViewOptions('split', vi.fn())

    expect(unsafeCSS).toMatch(/\[data-separator-content\]\s*\{\s*min-width: 0;/)
  })
})
