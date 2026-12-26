import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ReviewGeneralComposer } from '@/review/thread/composer/review-general-composer'

interface ComposerSetup {
  posted: boolean
  error?: string | null
}

function renderComposer({ posted, error = null }: ComposerSetup) {
  const postThread = vi.fn().mockResolvedValue(posted)
  render(<ReviewGeneralComposer postThread={postThread} error={error} />)
  return { postThread, box: screen.getByRole('textbox') as HTMLTextAreaElement }
}

describe('ReviewGeneralComposer', () => {
  it('cannot comment before something is typed', () => {
    renderComposer({ posted: true })

    expect((screen.getByRole('button', { name: 'Comment' }) as HTMLButtonElement).disabled).toBe(
      true,
    )
  })

  it.each([
    { posted: true, kept: '' },
    { posted: false, kept: '  looks good ' },
  ])(
    'posts a general comment and keeps the text only when posting failed',
    async ({ posted, kept }) => {
      const { postThread, box } = renderComposer({ posted })
      fireEvent.change(box, { target: { value: '  looks good ' } })

      fireEvent.click(screen.getByRole('button', { name: 'Comment' }))

      await waitFor(() => expect(box.value).toBe(kept))
      expect(postThread).toHaveBeenCalledWith({
        filePath: '',
        line: 0,
        startLine: 0,
        endLine: 0,
        side: 'new',
        body: 'looks good',
      })
    },
  )

  it('posts with the keyboard and shows the error of the last attempt', async () => {
    const { postThread, box } = renderComposer({ posted: true, error: 'Failed to post comment' })
    fireEvent.change(box, { target: { value: 'hi' } })

    fireEvent.keyDown(box, { key: 'Enter', metaKey: true })

    await waitFor(() => expect(postThread).toHaveBeenCalledTimes(1))
    expect(screen.getByText('Failed to post comment')).toBeTruthy()
  })
})
