import { APPLE_KEYBOARD, normalizeKey } from '@/lib/bridge/platform'

const CTRL_LABEL = 'Ctrl'
const CMD = 'cmd'
const CTRL = 'ctrl'
const MODIFIER_KEYS = [CTRL, CMD, 'alt', 'shift', 'meta']
const MODIFIER_LABELS: Record<string, { apple: string; other: string }> = {
  [CMD]: { apple: '⌘', other: CTRL_LABEL },
  [CTRL]: { apple: CTRL_LABEL, other: CTRL_LABEL },
  alt: { apple: '⌥', other: 'Alt' },
  shift: { apple: '⇧', other: 'Shift' },
  meta: { apple: '⌘', other: 'Meta' },
}
const SPECIAL_KEYS: Record<string, string> = {
  enter: 'Enter',
  return: 'Enter',
  tab: 'Tab',
  space: ' ',
  backspace: 'Backspace',
  delete: 'Delete',
  escape: 'Escape',
  esc: 'Escape',
  up: 'ArrowUp',
  down: 'ArrowDown',
  left: 'ArrowLeft',
  right: 'ArrowRight',
  pageup: 'PageUp',
  pagedown: 'PageDown',
  home: 'Home',
  end: 'End',
  insert: 'Insert',
}

interface ParsedKey {
  modifiers: string[]
  key: string
}

interface ParsedKeybinding {
  parts: ParsedKey[]
  isChord: boolean
}

function isModifier(part: string) {
  return MODIFIER_KEYS.includes(part)
}

function parseKeyCombination(combo: string): ParsedKey {
  const parts = combo
    .toLowerCase()
    .split('+')
    .map((p) => p.trim())
  const modifiers = [...new Set(parts.filter(isModifier))].sort()
  const key = parts.filter((part) => !isModifier(part)).at(-1) ?? ''

  return { modifiers, key: SPECIAL_KEYS[key] ?? key }
}

function parseKeybinding(binding: string): ParsedKeybinding {
  const normalized = normalizeKey(binding)

  const parts = normalized
    .split(/\s+/)
    .filter((p) => p.length > 0)
    .map(parseKeyCombination)

  return {
    parts,
    isChord: parts.length > 1,
  }
}

function formatModifier(modifier: string) {
  const labels = MODIFIER_LABELS[modifier]
  if (!labels) return modifier
  return APPLE_KEYBOARD ? labels.apple : labels.other
}

function formatKey(key: string) {
  if (key === ' ') return 'Space'
  if (key.startsWith('Arrow')) return key.replace('Arrow', '')
  if (key.length === 1) return key.toUpperCase()
  if (/^f\d{1,2}$/.test(key)) return key.toUpperCase()
  return key
}

export function keybindingToDisplay(binding: string): string[] {
  const parsed = parseKeybinding(binding.replace(/\bmod\b/gi, CMD))

  return parsed.parts.flatMap((part) => [
    ...part.modifiers.map(formatModifier),
    ...(part.key ? [formatKey(part.key)] : []),
  ])
}
