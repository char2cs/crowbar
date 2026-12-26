import { describe, expect, it } from 'vitest'
import { COMMENT_TABLE, renderCommentValue } from '@/__tests__/__fixtures__/plate/comment-plate'

describe('CommentTableCellHeaderElement', () => {
  it('renders header cells as th', () => {
    const cells = renderCommentValue(COMMENT_TABLE).querySelectorAll('th')
    expect([...cells].map((c) => c.textContent)).toEqual(['head', 'head 2'])
  })
})
