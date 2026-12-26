import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { ChatGlyph } from '@/components/ui/chat/chat-glyph'

afterEach(cleanup)

const CLAUDE = '<svg data-p="claude"></svg>'

describe('ChatGlyph', () => {
  it.each([
    [
      'the provider’s own artwork when there is any',
      CLAUDE,
      '[data-provider-icon]',
      '[data-chat-glyph]',
    ],
    ['a CHAT glyph when the provider is gone', '', '[data-chat-glyph]', '[data-provider-icon]'],
  ])('draws %s', (_name, svg, present, absent) => {
    const { container } = render(<ChatGlyph svg={svg} />)

    expect(container.querySelector(present)).not.toBeNull()
    expect(container.querySelector(absent)).toBeNull()
  })

  it.each([
    [CLAUDE, '[data-provider-icon]'],
    ['', '[data-chat-glyph]'],
  ])('takes the host’s sizing on either branch (%j)', (svg, selector) => {
    const { container } = render(<ChatGlyph svg={svg} className="size-3.5" />)

    expect(container.querySelector(selector)?.getAttribute('class')).toContain('size-3.5')
  })

  it('is inert to assistive tech since the row’s label names the chat', () => {
    render(<ChatGlyph svg={CLAUDE} />)

    expect(screen.queryByRole('img')).toBeNull()
  })
})
