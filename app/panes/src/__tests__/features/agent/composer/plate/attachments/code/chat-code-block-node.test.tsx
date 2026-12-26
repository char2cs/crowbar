import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { followSlotFeed, useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { pane, TYPE } from '@/__tests__/__fixtures__/sdk/slot-pane'

const FENCE = '```'

afterEach(() => {
  useSlotFeed.setState({ attachmentTypes: [], blockRenderers: [] })
})

describe('useCodeBlockPreview', () => {
  it.each([
    { name: 'a block renderer declares its language', lang: 'sketch', frames: 1 },
    { name: 'a block renderer declares another language', lang: 'go', frames: 0 },
  ])('draws a frame only when $name', ({ lang, frames }) => {
    useSlotFeed.setState({
      blockRenderers: [{ extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }],
    })
    render(<MarkdownMessageStatic>{`${FENCE}${lang}\nraw\n${FENCE}`}</MarkdownMessageStatic>)
    expect(document.querySelectorAll('iframe')).toHaveLength(frames)
    expect(screen.getByText('raw')).toBeInTheDocument()
  })

  it('hands the frame the exact text of the fence', () => {
    useSlotFeed.setState({
      blockRenderers: [{ extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }],
    })
    const text = '# "a"\n  \'b\' 50%'
    render(<MarkdownMessageStatic>{`${FENCE}sketch\n${text}\n${FENCE}`}</MarkdownMessageStatic>)
    const { hash } = new URL(document.querySelector('iframe')!.src)
    expect(decodeURIComponent(hash)).toBe(`#source=${text}`)
  })

  it.each([
    { name: 'a pasted text fence', lang: 'text-attachment:AbC123xy', label: /pasted text/i },
    {
      name: 'an extension attachment fence',
      lang: 'attachment:draw.sketch:b1',
      label: /unavailable/i,
    },
  ])('draws a chip for $name', ({ lang, label }) => {
    render(<MarkdownMessageStatic>{`${FENCE}${lang}\nbody\n${FENCE}`}</MarkdownMessageStatic>)
    expect(screen.getByText(label)).toBeInTheDocument()
  })

  it('opens an extension attachment with the blob its fence names', () => {
    const { client, deliver, posted } = pane()
    const stop = followSlotFeed(client)
    deliver({ kind: 'slot.attachment-types', items: [TYPE] })
    render(
      <MarkdownMessageStatic>{`${FENCE}attachment:draw.sketch:b7\nbody\n${FENCE}`}</MarkdownMessageStatic>,
    )
    fireEvent.click(screen.getByRole('button', { name: /sketch/i }))
    expect(JSON.parse(posted.at(-1)!)).toMatchObject({
      action: 'open',
      params: { type: 'draw.sketch', blob: 'b7' },
    })
    stop()
  })
})
