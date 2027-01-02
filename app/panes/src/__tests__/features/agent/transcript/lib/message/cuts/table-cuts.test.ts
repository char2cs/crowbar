import { describe, expect, it } from 'vitest'
import { tableCuts } from '@/features/agent/transcript/lib/message/cuts/table-cuts'

const HEAD = '| A | B |\n| :-- | --: |\n'

describe('tableCuts', () => {
  it('cuts before every row but the first, each under the head', () => {
    const text = `## Parts\n${HEAD}| 1 | 2 |\n| 3 | 4 |\n| 5 | 6 |\nno row`
    const cuts = tableCuts(text).map(({ at, opening }) => [opening, text.slice(at)])
    expect(cuts).toEqual([
      [HEAD, '| 3 | 4 |\n| 5 | 6 |\nno row'],
      [HEAD, '| 5 | 6 |\nno row'],
    ])
  })

  it.each([
    ['no rule below the head', '| A |\n| 1 |\n| 2 |'],
    ['a head of another width', '| A \\| B |\n| - | - |\n| 1 |\n| 2 |'],
    ['a table shown as code', `\`\`\`\n${HEAD}| 1 | 2 |\n| 3 | 4 |\n\`\`\``],
    ['nothing below the head', HEAD],
  ])('leaves %s alone', (_what, text) => {
    expect(tableCuts(text)).toEqual([])
  })
})
