import { APPLE_KEYBOARD } from '@/lib/shell/platform'

interface ParsedChord {
  mod: boolean
  shift: boolean
  alt: boolean
  key: string
}

const MOD = 'mod'
const SHIFT = 'shift'
const ALT = 'alt'
const MOD_NAMES = [MOD, 'cmd', 'ctrl', 'control', 'meta']
const ALT_NAMES = [ALT, 'option', 'opt']
const MODIFIER_KEYS = ['Control', 'Shift', 'Alt', 'Meta']

const KEY_LABELS: Record<string, string> = {
  arrowleft: '←',
  arrowright: '→',
  arrowup: '↑',
  arrowdown: '↓',
  '\\': '\\',
  enter: 'Enter',
}

function applyPart(result: ParsedChord, part: string): void {
  if (MOD_NAMES.includes(part)) {
    result.mod = true
    return
  }
  if (part === SHIFT) {
    result.shift = true
    return
  }
  if (ALT_NAMES.includes(part)) {
    result.alt = true
    return
  }
  result.key = part
}

function parseChord(chord: string): ParsedChord | null {
  const parts = chord
    .trim()
    .toLowerCase()
    .split('+')
    .map((p) => p.trim())
    .filter(Boolean)
  if (parts.length === 0) return null

  const result: ParsedChord = { mod: false, shift: false, alt: false, key: '' }
  for (const part of parts) applyPart(result, part)
  if (!result.key) return null
  return result
}

function stringifyChord(parsed: ParsedChord): string {
  const out: string[] = []
  if (parsed.mod) out.push(MOD)
  if (parsed.shift) out.push(SHIFT)
  if (parsed.alt) out.push(ALT)
  out.push(parsed.key.toLowerCase())
  return out.join('+')
}

function modifierPressed(e: KeyboardEvent): boolean {
  return APPLE_KEYBOARD ? e.metaKey : e.ctrlKey
}

export function normalizeChord(chord: string): string {
  const parsed = parseChord(chord)
  return parsed ? stringifyChord(parsed) : ''
}

export function chordFromEvent(e: KeyboardEvent): string | null {
  if (MODIFIER_KEYS.includes(e.key)) return null
  const parsed: ParsedChord = {
    mod: modifierPressed(e),
    shift: e.shiftKey,
    alt: e.altKey,
    key: e.key.toLowerCase(),
  }
  return stringifyChord(parsed)
}

export function eventMatchesChord(e: KeyboardEvent, chord: string): boolean {
  const parsed = parseChord(chord)
  if (!parsed) return false
  if (parsed.mod !== modifierPressed(e)) return false
  if (parsed.shift !== e.shiftKey) return false
  if (parsed.alt !== e.altKey) return false
  return e.key.toLowerCase() === parsed.key
}

export function formatChord(chord: string): string {
  const parsed = parseChord(chord)
  if (!parsed) return ''
  const parts: string[] = []
  if (parsed.mod) parts.push(APPLE_KEYBOARD ? '⌘' : 'Ctrl')
  if (parsed.shift) parts.push(APPLE_KEYBOARD ? '⇧' : 'Shift')
  if (parsed.alt) parts.push(APPLE_KEYBOARD ? '⌥' : 'Alt')
  parts.push(KEY_LABELS[parsed.key] ?? parsed.key.toUpperCase())
  return APPLE_KEYBOARD ? parts.join('') : parts.join('+')
}
