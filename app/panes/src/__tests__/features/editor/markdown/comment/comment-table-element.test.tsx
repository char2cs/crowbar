import { describe, expect, it } from 'vitest'
import { COMMENT_TABLE, renderCommentValue } from '@/__tests__/__fixtures__/plate/comment-plate'

describe('CommentTableElement', () => {
  it('renders a table whose rows sit in one tbody', () => {
    const container = renderCommentValue(COMMENT_TABLE)
    const table = container.querySelector('table')
    expect(table).not.toBeNull()
    expect(table?.querySelectorAll(':scope > tbody')).toHaveLength(1)
    expect(table?.querySelectorAll('tbody > tr')).toHaveLength(2)
  })
})
