import { isImeKey } from '@/lib/interaction/is-ime-key'
import { resolveKeyOverride } from './terminal-key-overrides'

const ESCAPE = '\x1b'
const DELETE = '\x7f'
const BACK_TAB = '\x1b[Z'
const CTRL_RANGE_START = 64
const CTRL_RANGE_END = 95
const SHIFT = 1
const ALT = 2
const CTRL = 4

const ARROWS: Readonly<Partial<Record<string, string>>> = {
  ArrowUp: 'A',
  ArrowDown: 'B',
  ArrowRight: 'C',
  ArrowLeft: 'D',
}
const WITHIN_A_LINE = ['ArrowLeft', 'ArrowRight', 'Backspace']

export function ctrlChord(char: string): string | null {
  const code = char.toUpperCase().charCodeAt(0)
  const inRange = code >= CTRL_RANGE_START && code <= CTRL_RANGE_END
  return inRange ? String.fromCharCode(code - CTRL_RANGE_START) : null
}

function arrow(event: KeyboardEvent, letter: string): string {
  const held =
    Number(event.shiftKey) * SHIFT + Number(event.altKey) * ALT + Number(event.ctrlKey) * CTRL
  return held === 0 ? `${ESCAPE}[${letter}` : `${ESCAPE}[1;${held + 1}${letter}`
}

function namedKey(event: KeyboardEvent): string | null {
  const letter = ARROWS[event.key]
  if (letter) return arrow(event, letter)
  if (event.key === 'Escape') return ESCAPE
  if (event.key === 'Tab') return event.shiftKey ? BACK_TAB : '\t'
  if (event.key === 'Backspace') return event.altKey ? `${ESCAPE}${DELETE}` : DELETE
  return resolveKeyOverride(event)
}

function optionLetter(event: KeyboardEvent): string | null {
  const letter = /^(?:Key|Digit)(.)$/.exec(event.code)?.[1]
  if (!event.altKey || !letter) return null
  return `${ESCAPE}${event.shiftKey ? letter : letter.toLowerCase()}`
}

function chord(event: KeyboardEvent): string | null {
  if (event.ctrlKey && event.key.length === 1) return ctrlChord(event.key)
  return optionLetter(event)
}

export function resolveLineKey(event: KeyboardEvent, line: string): string | null {
  if (event.metaKey || isImeKey(event)) return null
  if (line !== '' && WITHIN_A_LINE.includes(event.key)) return null
  const bytes = namedKey(event) ?? chord(event)
  return bytes === null ? null : line + bytes
}
