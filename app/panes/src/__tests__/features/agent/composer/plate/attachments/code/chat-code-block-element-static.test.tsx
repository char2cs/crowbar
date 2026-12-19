import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'

const FENCE = '```'

afterEach(() => {
  useSlotFeed.setState({ attachmentTypes: [], blockRenderers: [] })
})

describe('ChatCodeBlockElementStatic', () => {
  it('renders a plain code block for a bare text-attachment fence with no id', () => {
    render(
      <MarkdownMessageStatic>
        {`${FENCE}text-attachment\njust discussing the feature\n${FENCE}`}
      </MarkdownMessageStatic>,
    )
    expect(screen.getByText('just discussing the feature')).toBeInTheDocument()
    expect(screen.queryByText(/pasted text/i)).toBeNull()
  })

  it('renders a plain code block for an unrelated language tag', () => {
    render(<MarkdownMessageStatic>{`${FENCE}go\nfunc main() {}\n${FENCE}`}</MarkdownMessageStatic>)
    expect(document.querySelector('pre')?.textContent).toContain('func main')
    expect(screen.queryByText(/pasted text/i)).toBeNull()
  })

  it('renders a pill for a fence with a valid id, keeping the raw text mounted but hidden', () => {
    render(
      <MarkdownMessageStatic>
        {`${FENCE}text-attachment:AbC123xy\nsome long pasted text\n${FENCE}`}
      </MarkdownMessageStatic>,
    )
    expect(screen.getByRole('button', { name: /pasted text/i })).toBeInTheDocument()
    expect(screen.getByText('some long pasted text').closest('.hidden')).not.toBeNull()
  })

  it.each([
    {
      name: 'its extension declares the type',
      types: [{ extensionId: 'draw', id: 'draw.sketch', title: 'Sketch', mime: [], open: 'open' }],
      shown: 'Sketch',
      unavailable: false,
    },
    { name: 'its extension is off', types: [], shown: 'draw.sketch', unavailable: true },
  ])('renders an extension attachment chip when $name', ({ types, shown, unavailable }) => {
    useSlotFeed.setState({ attachmentTypes: types })
    render(
      <MarkdownMessageStatic>{`${FENCE}attachment:draw.sketch:b1\nb1\n${FENCE}`}</MarkdownMessageStatic>,
    )
    expect(screen.getByText(shown)).toBeInTheDocument()
    expect(screen.queryByText('unavailable') !== null).toBe(unavailable)
  })

  it.each([
    {
      name: 'a block renderer declares its language',
      renderers: [{ extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }],
      frames: 1,
    },
    { name: 'no block renderer declares its language', renderers: [], frames: 0 },
  ])('draws a fenced block as a frame only when $name', ({ renderers, frames }) => {
    useSlotFeed.setState({ blockRenderers: renderers })
    render(<MarkdownMessageStatic>{`${FENCE}sketch\nraw sketch\n${FENCE}`}</MarkdownMessageStatic>)
    const frame = document.querySelector('iframe')
    expect(document.querySelectorAll('iframe')).toHaveLength(frames)
    if (frame) expect(frame.src).toContain('/panes/ext/draw/ui/block.html')
    expect(screen.getByText('raw sketch')).toBeInTheDocument()
  })
})
