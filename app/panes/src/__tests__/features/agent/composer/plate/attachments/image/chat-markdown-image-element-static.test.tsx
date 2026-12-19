import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

afterEach(cleanup)

describe('ChatMarkdownImageElementStatic', () => {
  it('renders a settled image without a drag handle', () => {
    render(
      <MarkdownMessageStatic>{'![a photo](https://example.com/photo.png)'}</MarkdownMessageStatic>,
    )
    expect(screen.getByAltText('a photo')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /reorder this attachment/i })).toBeNull()
  })
})
