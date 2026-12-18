import { useDndContext } from '@dnd-kit/core'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

describe('ChatParagraphElement', () => {
  it.each([
    ['live, with no DndScope ancestor at all', MarkdownMessage],
    ['settled, static', MarkdownMessageStatic],
  ])('renders a plain paragraph with no drop line when %s', (_, Message) => {
    expect(() => render(<Message>{'just some text'}</Message>)).not.toThrow()
    const paragraph = screen.getByText('just some text').closest('.slate-p')
    expect(paragraph).not.toBeNull()
    expect(paragraph!.querySelector('[data-line]')).toBeNull()
  })
})

describe('streaming message paragraphs', () => {
  it('are not drop targets: a read-only message never receives an attachment', () => {
    let registered = -1
    function Probe() {
      registered = useDndContext().droppableContainers.getEnabled().length
      return null
    }
    render(
      <DndScope>
        <Probe />
        <MarkdownMessage>{'one\n\ntwo'}</MarkdownMessage>
      </DndScope>,
    )
    expect(screen.getByText('two')).toBeTruthy()
    expect(registered).toBe(0)
  })
})
