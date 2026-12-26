import { describe, expect, it } from 'vitest'
import { COMMENT_CODE, renderCommentValue } from '@/__tests__/__fixtures__/plate/comment-plate'

describe('CommentCodeLineElement', () => {
  it('renders the text of a code line inside the code block', () => {
    const container = renderCommentValue(COMMENT_CODE)
    expect(container.textContent).toContain('const a = 1')
  })
})
