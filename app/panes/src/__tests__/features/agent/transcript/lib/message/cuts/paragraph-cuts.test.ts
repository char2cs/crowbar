import { NodeApi } from 'platejs'
import { describe, expect, it } from 'vitest'
import { chatMarkdownToReading } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { paragraphCuts } from '@/features/agent/transcript/lib/message/cuts/paragraph-cuts'

const LENGTH = 200_000
const many = (one: string) => one.repeat(Math.ceil(LENGTH / one.length))

const piecesOf = (text: string) => {
  const cuts = [0, ...paragraphCuts(text)]
  return cuts.map((from, at) => text.slice(from, cuts[at + 1]))
}

const letters = (text: string) => text.replace(/\s/g, '')

describe('paragraphCuts', () => {
  it.each([
    ['lines', many('12:00:01 [info] GET /a_b_c 200 <ok> *x*\n'), /\n$/],
    ['one line of words', many('some _words_ 2. - and # more '), /\s$/],
    ['one line without a space', many('!function(e,t){_a=e*t*2;return[_a]}(1,2);'), /./],
    ['signs of two halves', many('a\u{1F600}'), /./],
  ])('cuts %s into pieces that stay plain text', (_what, text, end) => {
    const pieces = piecesOf(text)
    expect(pieces.length).toBeGreaterThan(5)
    expect(pieces.slice(0, -1).every((piece) => end.test(piece))).toBe(true)
    const read = pieces.map((piece) => chatMarkdownToReading(piece))
    expect(read.flat().map((node) => node.type)).toEqual(pieces.map(() => 'p'))
    expect(letters(read.flat().map(NodeApi.string).join(''))).toBe(letters(text))
  })

  it.each([
    ['a short one', 'some words '.repeat(200)],
    ['a list', many('- a point\n')],
    ['a numbered line', many('2. some words ')],
    ['code set in by spaces', many('    let a = 1\n')],
    ['a table', `| a | b |\n| --- | --- |\n${many('| one | two |\n')}`],
    ['a table without outer lines', `a | b\n--- | ---\n${many('one | two\n')}`],
    ['a quote', many('> said\n')],
    ['a heading', `# ${many('word ')}`],
    ['lines with a heading between', `${many('word\n')}# Part\n${many('word\n')}`],
    ['two paragraphs', `${many('word ')}\n\n${many('word ')}`],
    ['lines with no place to start anew', many('(((((((((\n')],
  ])('leaves %s whole', (_what, text) => {
    expect(paragraphCuts(text)).toEqual([])
  })
})
