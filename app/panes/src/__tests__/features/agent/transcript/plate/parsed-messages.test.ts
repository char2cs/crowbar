import { describe, expect, it, vi } from 'vitest'
import * as serialization from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { createParsedMessages } from '@/features/agent/transcript/plate/parsed-messages'

describe('createParsedMessages', () => {
  it('parses a text once per set of ready grammars and hands out copies', () => {
    const parse = vi.spyOn(serialization, 'chatMarkdownToReading')
    const messages = createParsedMessages()

    const first = messages.read('hello', 0)
    const again = messages.read('hello', 0)
    expect(again).toEqual(first)
    expect(again).not.toBe(first)
    expect(parse).toHaveBeenCalledTimes(1)

    messages.read('hello', 1)
    expect(parse).toHaveBeenCalledTimes(2)

    createParsedMessages().read('hello', 0)
    expect(parse).toHaveBeenCalledTimes(3)
    parse.mockRestore()
  })
})
