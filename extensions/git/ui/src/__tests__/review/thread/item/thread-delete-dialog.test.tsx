import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ThreadDeleteDialog } from '@/review/thread/item/thread-delete-dialog'

describe('ThreadDeleteDialog', () => {
  it.each([
    {
      target: { messageId: 'm2', isRoot: false },
      replies: 0,
      title: 'Delete this comment?',
      description: 'This permanently deletes this reply.',
    },
    {
      target: { messageId: 'm1', isRoot: true },
      replies: 0,
      title: 'Delete this thread?',
      description: 'This permanently deletes the comment and its thread.',
    },
    {
      target: { messageId: 'm1', isRoot: true },
      replies: 2,
      title: 'Delete this thread?',
      description: 'This permanently deletes the whole thread, including all replies.',
    },
  ])('explains deleting $target.messageId with $replies replies', (scenario) => {
    render(
      <ThreadDeleteDialog
        target={scenario.target}
        replyCount={scenario.replies}
        onConfirm={vi.fn()}
        onCancel={vi.fn()}
      />,
    )

    expect(
      screen.getByRole('alertdialog', { name: scenario.title, description: scenario.description }),
    ).toBeTruthy()
  })

  it('confirms and cancels', () => {
    const onConfirm = vi.fn()
    const onCancel = vi.fn()
    render(
      <ThreadDeleteDialog
        target={{ messageId: 'm1', isRoot: true }}
        replyCount={0}
        onConfirm={onConfirm}
        onCancel={onCancel}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Delete' }))
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(onConfirm).toHaveBeenCalledTimes(1)
    expect(onCancel).toHaveBeenCalledTimes(1)
  })
})
