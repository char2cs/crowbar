import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

afterEach(cleanup)

describe('CodeLeafStatic', () => {
  it('selects the spaces around an inline code span as written', () => {
    const { container } = render(
      <MarkdownMessageStatic>{'run `make dev` first'}</MarkdownMessageStatic>,
    )
    expect(container.textContent).toBe('run make dev first')
  })
})
