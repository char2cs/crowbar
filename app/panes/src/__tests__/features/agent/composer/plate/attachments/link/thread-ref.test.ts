import { describe, expect, it } from 'vitest'
import {
  threadOfUrl,
  withThreadNames,
} from '@/features/agent/composer/plate/attachments/link/thread-ref'

describe('threadOfUrl', () => {
  it.each([
    ['chats/t-2', 't-2'],
    ['chats/t2/attachments/a.png', null],
    ['https://example.com/chats/t2', null],
    ['docs/chats/t2', null],
  ])('reads %s', (url, threadId) => {
    expect(threadOfUrl(url)).toBe(threadId)
  })
})

describe('withThreadNames', () => {
  it.each([
    ['go on from [Ledger](chats/t2) now', 'go on from Ledger now'],
    ['[a \\[b\\] \\_c\\_](chats/t2)', 'a [b] _c_'],
    ['![a](chats/t2)', '![a](chats/t2)'],
    ['[a.png](chats/t2/attachments/a.png)', '[a.png](chats/t2/attachments/a.png)'],
  ])('reads %s', (markdown, words) => {
    expect(withThreadNames(markdown)).toBe(words)
  })
})
