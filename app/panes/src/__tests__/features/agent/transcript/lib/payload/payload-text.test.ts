import { describe, expect, it } from 'vitest'
import { payloadText, plain } from '@/features/agent/transcript/lib/payload/payload-text'

const ESC = String.fromCharCode(27)
const BEL = String.fromCharCode(7)

describe('plain', () => {
  it.each([
    ['a colour code', `${ESC}[31mred${ESC}[0m`, 'red'],
    ['a title set with BEL', `${ESC}]0;title${BEL}text`, 'text'],
    ['a title set with ST', `${ESC}]0;title${ESC}\\text`, 'text'],
    ['text with nothing to strip', 'plain', 'plain'],
  ])('strips %s', (_, text, expected) => {
    expect(plain(text)).toBe(expected)
  })
})

describe('payloadText', () => {
  it.each([
    ['an object as key and value lines', '{"a":1,"b":"x"}', 'a: 1\nb: x'],
    ['a nested object indented under its key', '{"a":{"b":true}}', 'a:\n  b: true'],
    ['a list as dashed lines', '["x",2]', '- x\n- 2'],
    ['an empty string value quoted', '{"a":""}', 'a: ""'],
    ['a multi-line string value as a block', '{"a":"one\\ntwo\\n"}', 'a: |\n  one\n  two'],
    ['a null value as null', '{"a":null}', 'a: null'],
    ['a JSON string as the string', '"hello"', 'hello'],
    ['a JSON number as it was written', '42', '42'],
    ['an empty object as it was written', '{}', '{}'],
    ['text that is not JSON with colour stripped', `${ESC}[1mnot json${ESC}[0m`, 'not json'],
  ])('shows %s', (_, text, expected) => {
    expect(payloadText(text)).toBe(expected)
  })
})
