import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { MarkdownCommentEditor } from '@/features/editor/markdown/plate/comment/markdown-comment-editor'

vi.hoisted(() => {
  InputEvent.prototype.getTargetRanges = () => []
})

afterEach(cleanup)

describe('MarkdownCommentEditor', () => {
  it.each([
    ['spellcheck', 'false'],
    ['autocorrect', 'off'],
  ])('opts the comment out of smart substitution with %s=%s', (attribute, value) => {
    render(<MarkdownCommentEditor onChange={vi.fn()} onSubmit={vi.fn()} onCancel={vi.fn()} />)
    expect(screen.getByRole('textbox')).toHaveAttribute(attribute, value)
  })
})
