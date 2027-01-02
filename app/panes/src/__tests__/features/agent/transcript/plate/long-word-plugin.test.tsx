import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

const DRAWN = [
  ['a settled message', MarkdownMessageStatic],
  ['a message that is coming in', MarkdownMessage],
] as const

const SPLIT: [string, string, number][] = [
  ['a word without an end', 'y'.repeat(5000), 3],
  ['such a word between others', `see ${'y'.repeat(3000)} there`, 2],
  ['one of pictures', '🙂'.repeat(2100), 2],
  ['ordinary words', 'some words '.repeat(1000).trim(), 0],
  ['a language written without spaces', '漢'.repeat(5000), 0],
]

describe.each(DRAWN)('a long word in %s', (_name, Message) => {
  it.each(SPLIT)('may break inside %s', (_what, text, pieces) => {
    const { container } = render(<Message>{text}</Message>)
    expect(container.querySelectorAll('wbr')).toHaveLength(pieces)
    expect(container.textContent).toBe(text)
  })
})
