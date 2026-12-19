import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'

afterEach(cleanup)

const PHOTO = '![a photo](https://example.com/photo.png)'

function renderWithDnd() {
  return render(
    <DndScope>
      <MarkdownMessage>{PHOTO}</MarkdownMessage>
    </DndScope>,
  )
}

describe('ChatMarkdownImageElement', () => {
  it.each([
    { name: 'a drag handle', button: /reorder this attachment/i },
    { name: 'a delete button', button: /remove this attachment/i },
  ])('renders $name for an interactive image', ({ button }) => {
    renderWithDnd()
    expect(screen.getByRole('button', { name: button })).toBeInTheDocument()
  })

  it('removes the image when its delete button is clicked', async () => {
    renderWithDnd()
    fireEvent.click(screen.getByRole('button', { name: /remove this attachment/i }))
    await vi.waitFor(() => expect(screen.queryByAltText('a photo')).toBeNull())
  })
})
