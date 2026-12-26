import { describe, expect, it } from 'vitest'
import { COMMENT_TABLE, renderCommentValue } from '@/__tests__/__fixtures__/plate/comment-plate'

describe('CommentTableRowElement', () => {
  it('renders each table row as a tr holding its cells', () => {
    const rows = renderCommentValue(COMMENT_TABLE).querySelectorAll('tr')
    expect(rows).toHaveLength(2)
    expect(rows[1]?.textContent).toBe('onetwo')
  })
})
