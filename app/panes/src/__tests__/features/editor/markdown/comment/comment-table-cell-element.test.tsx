import { describe, expect, it } from 'vitest'
import { COMMENT_TABLE, renderCommentValue } from '@/__tests__/__fixtures__/plate/comment-plate'

describe('CommentTableCellElement', () => {
  it('renders body cells as td', () => {
    const cells = renderCommentValue(COMMENT_TABLE).querySelectorAll('td')
    expect([...cells].map((c) => c.textContent)).toEqual(['one', 'two'])
  })
})
