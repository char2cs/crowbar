import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { GutterCommentButton } from '@/review/components/diff/gutter-comment-button'

describe('GutterCommentButton', () => {
  it('starts a comment on the hovered line', () => {
    const onStart = vi.fn()
    render(
      <GutterCommentButton
        path="a.ts"
        getHoveredLine={() => ({ lineNumber: 12, side: 'deletions' })}
        onStart={onStart}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Comment on a line in a.ts' }))

    expect(onStart).toHaveBeenCalledWith('a.ts', { start: 12, end: 12, side: 'deletions' })
  })

  it.each([undefined, null, 'x'])('starts nothing when the hovered line is %s', (hovered) => {
    const onStart = vi.fn()
    render(<GutterCommentButton path="a.ts" getHoveredLine={() => hovered} onStart={onStart} />)

    fireEvent.click(screen.getByRole('button'))

    expect(onStart).not.toHaveBeenCalled()
  })
})
