import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { AgentChatGlyph } from '@/features/agent/shared/agent-chat-glyph'

afterEach(cleanup)

const CLAUDE = '<svg data-p="claude"></svg>'

describe('AgentChatGlyph', () => {
  it.each([
    [
      'a loading spinner while the agent works',
      true,
      '[data-flicker-spinner]',
      '[data-provider-icon]',
    ],
    [
      'the provider artwork once it is idle',
      false,
      '[data-provider-icon]',
      '[data-flicker-spinner]',
    ],
  ])('draws %s', (_name, working, present, absent) => {
    const { container } = render(<AgentChatGlyph providerIcon={CLAUDE} working={working} />)

    expect(container.querySelector(present)).not.toBeNull()
    expect(container.querySelector(absent)).toBeNull()
  })

  it.each([
    [true, '[data-flicker-spinner]'],
    [false, '[data-provider-icon]'],
  ])('takes the host’s sizing when working is %j', (working, selector) => {
    const { container } = render(
      <AgentChatGlyph providerIcon={CLAUDE} working={working} className="size-3.5" />,
    )

    expect(container.querySelector(selector)?.getAttribute('class')).toContain('size-3.5')
  })
})
