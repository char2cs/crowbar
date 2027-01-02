import { describe, expect, it } from 'vitest'
import { listCuts } from '@/features/agent/transcript/lib/message/cuts/list-cuts'

const fromEach = (text: string) =>
  listCuts(text).map(({ at, opening = '', resume = at }) => opening + text.slice(resume))

describe('listCuts', () => {
  it.each([
    ['cuts before every item but the first', 'Files:\n- a\n  - x\n- b\n- c', ['- b\n- c', '- c']],
    ['keeps the numbers of a list that counts', '9. a\n10. b\n11. c', ['10. b\n11. c', '11. c']],
    ['writes the number of a list that does not', '10. a\n1. b', ['11. b']],
    ['keeps the width of a number that was longer', '1. a\n003. b', ['002. b']],
    ['moves what lies below a wider number', '9. a\n9. b\n\n   more', ['10. b\n\n    more']],
    ['leaves code at the edge as it is', '9. a\n9. b\n```\n  x\n```', ['10. b\n```\n  x\n```']],
  ])('%s', (_what, text, parts) => {
    expect(fromEach(text)).toEqual(parts)
  })
})
