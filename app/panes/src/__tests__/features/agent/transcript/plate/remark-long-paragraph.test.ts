import { describe, expect, it, onTestFinished } from 'vitest'
import { NodeApi } from 'platejs'
import {
  chatMarkdownToReading,
  chatMarkdownToValue,
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'

const LONG = 20_000
const STEPS = ['enter', 'exit']
const filled = (line: string, length: number) => line.repeat(Math.ceil(length / line.length)).trim()
const prose = filled('some words where the *log* goes on ', LONG)

interface Tokenizer {
  events: unknown[]
}

const tokenizerOf = (event: unknown) =>
  Array.isArray(event) && STEPS.includes(event[0] as string) ? (event[2] as Tokenizer) : undefined

function eventsWalkedToTakeSomeBack(read: () => unknown) {
  const own = Object.getOwnPropertyDescriptor(Array.prototype, 'push')!
  const push = Array.prototype.push
  const standing = new WeakMap<Tokenizer, number>()
  let walked = 0
  function counted(this: unknown[], ...added: unknown[]) {
    const tokenizer = tokenizerOf(added[0])
    const before = this.length
    if (tokenizer && before < (standing.get(tokenizer) ?? 0)) walked += before
    if (tokenizer) standing.set(tokenizer, before + 1)
    return Reflect.apply(push, this, added)
  }
  const restore = () => void Object.defineProperty(Array.prototype, 'push', own)
  Object.defineProperty(Array.prototype, 'push', { ...own, value: counted })
  onTestFinished(restore)
  read()
  restore()
  return walked
}

describe('a paragraph of many thousands of letters', () => {
  it('is read without walking over what was read, again and again', () => {
    const walked = eventsWalkedToTakeSomeBack(() => chatMarkdownToReading(prose))
    expect(walked).toBeLessThan(prose.length)
  })

  it.each([
    ['one line', prose],
    ['a log', filled('12:00:01 [info] GET /a_b_c 200 <ok> `3ms`\n', LONG)],
    ['a minified file', filled('!function(e,t){var _a=e*t*2;return[_a]}(1,2);', LONG)],
  ])('shows %s as it was written', (_what, text) => {
    const value = chatMarkdownToReading(`# Title\n\n${text}\n\nand *more*`)
    expect(value.map((node) => node.type)).toEqual(['h1', 'p', 'p'])
    expect(NodeApi.string(value[1]!)).toBe(text)
    expect(value[2]?.children).toContainEqual({ text: 'more', italic: true })
  })

  it('is shown so in place of a heading that never ends', () => {
    const value = chatMarkdownToReading(`# Title\n# ${prose}\n## Part`)
    expect(value.map((node) => node.type)).toEqual(['h1', 'p', 'h2'])
    expect(NodeApi.string(value[1]!)).toBe(`# ${prose}`)
  })

  it('keeps its place in a list', () => {
    const [item] = chatMarkdownToReading(`- ${prose}\n- short`)
    expect(item).toMatchObject({ type: 'p', listStyleType: 'disc' })
    expect(NodeApi.string(item!)).toBe(prose)
  })

  it('stays Markdown while it is of an ordinary length', () => {
    const text = filled('some *strong* `words` and [a link](https://a.b)\n', 15_000)
    expect(chatMarkdownToReading(text)).toEqual(chatMarkdownToValue(text))
  })
})
