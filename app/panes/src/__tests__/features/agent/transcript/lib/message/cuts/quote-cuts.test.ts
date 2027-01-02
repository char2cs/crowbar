import { describe, expect, it } from 'vitest'
import { quoteCuts } from '@/features/agent/transcript/lib/message/cuts/quote-cuts'

describe('quoteCuts', () => {
  it('cuts between the paragraphs of a quote', () => {
    const text = 'They said:\n> a\n> on\n>\n> b\n>\n>c\nlast'
    const cuts = quoteCuts(text).map(({ at }) => text.slice(at))
    expect(cuts).toEqual(['> b\n>\n>c\nlast', '>c\nlast'])
  })

  it.each([
    ['one paragraph', '> a\n> b'],
    ['a note with a title', '> [!NOTE]\n> a\n>\n> b'],
    ['a quote shown as code', '```\n> a\n>\n> b\n```'],
    ['a list in a quote', '> - a\n>\n> - b'],
    ['text without a quote', 'a\nb'],
  ])('leaves %s alone', (_what, text) => {
    expect(quoteCuts(text)).toEqual([])
  })
})
