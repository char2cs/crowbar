import { describe, expect, it } from 'vitest'
import { ListScan } from '@/features/agent/transcript/lib/message/cuts/list-scan'
import { linesFrom } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

function numbersIn(text: string): string[] {
  const scan = new ListScan()
  const entries = [...linesFrom(text, 0)].flatMap((line) => scan.read(line) ?? [])
  return entries.map(({ number, goesOn }) => `${number}${goesOn ? '' : ' first'}`)
}

describe('ListScan', () => {
  it.each([
    ['counts on from the first number', '3. a\n3. b\n\n3. c', ['3 first', '4', '5']],
    ['leaves what lies within an item alone', '1. a\n   1. x\n\n   1. y\n1. b', ['1 first', '2']],
    ['begins anew with another sign', '1. a\n1) b\n1) c', ['1 first', '1 first', '2']],
    ['begins anew below a title', '1. a\n# T\n1. b', ['1 first', '1 first']],
    ['begins anew below a line across', '- a\n- - -\n- b', ['0 first', '0 first']],
    ['reads no items in code', '1. a\n```\n1. x\n```\n1. b', ['1 first', '1 first']],
    ['reads no items in HTML', '<div>\n- x\n</div>\n\n- a', ['0 first']],
    ['knows a number in running text from a list', 'born in\n1984. so\n1. a', ['1 first']],
    ['goes on past a line that lost its indent', '1. a\nmore\n1. b', ['1 first', '2']],
    ['ends with text that stands apart', '1. a\n\n text\n\n1. b', ['1 first', '1 first']],
  ])('%s', (_what, text, numbers) => {
    expect(numbersIn(text)).toEqual(numbers)
  })
})
