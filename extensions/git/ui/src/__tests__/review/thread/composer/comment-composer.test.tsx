import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { CommentComposer } from '@/review/thread/composer/comment-composer'

function renderComposer(initialValue?: string) {
  const onSubmit = vi.fn()
  const onCancel = vi.fn()
  render(
    <CommentComposer
      placeholder="Reply…"
      submitLabel="Reply"
      initialValue={initialValue}
      onSubmit={onSubmit}
      onCancel={onCancel}
    />,
  )
  return { onSubmit, onCancel, box: screen.getByRole('textbox') }
}

describe('CommentComposer', () => {
  it('submits the trimmed text with the button', () => {
    const { onSubmit, box } = renderComposer()
    fireEvent.change(box, { target: { value: '  looks good  ' } })

    fireEvent.click(screen.getByRole('button', { name: 'Reply' }))

    expect(onSubmit).toHaveBeenCalledWith('looks good')
  })

  it('cannot submit an empty comment', () => {
    const { onSubmit, box } = renderComposer()
    fireEvent.change(box, { target: { value: '   ' } })

    fireEvent.click(screen.getByRole('button', { name: 'Reply' }))
    fireEvent.keyDown(box, { key: 'Enter', ctrlKey: true })

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it.each([
    { key: { key: 'Enter', metaKey: true }, submits: true },
    { key: { key: 'Enter', ctrlKey: true }, submits: true },
    { key: { key: 'Enter' }, submits: false },
  ])('with $key the comment is submitted: $submits', ({ key, submits }) => {
    const { onSubmit, box } = renderComposer('draft')

    fireEvent.keyDown(box, key)

    expect(onSubmit).toHaveBeenCalledTimes(submits ? 1 : 0)
  })

  it('cancels with Escape and with the Cancel button', () => {
    const { onCancel, box } = renderComposer('draft')

    fireEvent.keyDown(box, { key: 'Escape' })
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(onCancel).toHaveBeenCalledTimes(2)
  })
})
