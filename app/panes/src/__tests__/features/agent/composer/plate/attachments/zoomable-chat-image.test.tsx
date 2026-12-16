import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DndScope } from '@/features/agent/chat/dnd-scope'
import { MarkdownMessage } from '@/features/agent/transcript/plate/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/markdown-message-static'

afterEach(cleanup)

const PHOTO = '![a photo](https://example.com/photo.png)'

const SURFACES = [
  {
    name: 'a settled image',
    draw: () => render(<MarkdownMessageStatic>{PHOTO}</MarkdownMessageStatic>),
  },
  {
    name: 'an interactive image',
    draw: () =>
      render(
        <DndScope>
          <MarkdownMessage>{PHOTO}</MarkdownMessage>
        </DndScope>,
      ),
  },
]

describe('ZoomableChatImage', () => {
  it.each(SURFACES)('caps $name at a fixed max height', ({ draw }) => {
    draw()
    expect(screen.getByAltText('a photo').className).toContain('max-h-80')
  })

  it.each(SURFACES)('opens a lightbox for $name on click, closed by default', ({ draw }) => {
    draw()
    expect(screen.getAllByAltText('a photo')).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: 'a photo' }))
    expect(screen.getAllByAltText('a photo')).toHaveLength(2)
  })

  it('closes on the close button, back to just the one inline thumbnail', async () => {
    SURFACES[0]!.draw()
    fireEvent.click(screen.getByRole('button', { name: 'a photo' }))
    fireEvent.click(screen.getByRole('button', { name: 'Close' }))
    await vi.waitFor(() => expect(screen.getAllByAltText('a photo')).toHaveLength(1))
  })
})
