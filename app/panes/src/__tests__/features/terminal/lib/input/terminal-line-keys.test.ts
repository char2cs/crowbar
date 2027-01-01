import { describe, expect, it } from 'vitest'
import { resolveLineKey } from '@/features/terminal/lib/input/terminal-line-keys'

const press = (key: string, held: KeyboardEventInit = {}) =>
  new KeyboardEvent('keydown', { key, ...held })

describe('resolveLineKey', () => {
  it.each([
    ['Escape', {}, '\x1b'],
    ['Tab', {}, '\t'],
    ['Tab', { shiftKey: true }, '\x1b[Z'],
    ['ArrowUp', {}, '\x1b[A'],
    ['ArrowLeft', {}, '\x1b[D'],
    ['ArrowRight', { ctrlKey: true }, '\x1b[1;5C'],
    ['ArrowLeft', { altKey: true }, '\x1b[1;3D'],
    ['Backspace', {}, '\x7f'],
    ['Backspace', { altKey: true }, '\x1b\x7f'],
    ['Enter', { shiftKey: true }, '\x1b[13;2u'],
    ['c', { ctrlKey: true, code: 'KeyC' }, '\x03'],
    ['∫', { altKey: true, code: 'KeyB' }, '\x1bb'],
  ])('%s with %o is what a shell expects', (name, held, bytes) => {
    expect(resolveLineKey(press(name, held), '')).toBe(bytes)
  })

  it.each([
    ['a letter', '', press('a', { code: 'KeyA' })],
    ['a letter with Command', '', press('v', { code: 'KeyV', metaKey: true })],
    ['Delete within a line', 'ls', press('Backspace')],
    ['an arrow within a line', 'ls', press('ArrowLeft')],
    ['Return', 'ls', press('Enter')],
    ['a key of an input method', '', press('Escape', { isComposing: true })],
  ])('leaves %s to the field', (_case, typed, event) => {
    expect(resolveLineKey(event, typed)).toBeNull()
  })

  it('puts the typed line before a key that acts on it', () => {
    expect(resolveLineKey(press('Tab'), 'cd sr')).toBe('cd sr\t')
  })
})
