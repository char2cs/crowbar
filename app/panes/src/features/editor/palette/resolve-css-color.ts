import { cssColorToHex } from '@/lib/styling/css-color'
import type { SyntaxTokenKey } from '@/features/editor/palette/syntax-token-key'
import { SYNTAX_TOKEN_KEYS } from '@/features/editor/palette/syntax-token-key'
import type { TerminalAnsiKey } from '@/features/editor/palette/terminal-ansi-key'
import { TERMINAL_ANSI_KEYS } from '@/features/editor/palette/terminal-ansi-key'

export function resolveCssVar(name: string, el: Element = document.documentElement): string | null {
  const raw = getComputedStyle(el).getPropertyValue(name).trim()
  if (!raw) return null

  return cssColorToHex(raw.startsWith('var(') ? computedColorOf(raw) : raw)
}

function computedColorOf(cssValue: string): string {
  const tmp = document.createElement('span')
  tmp.style.color = cssValue
  document.body.appendChild(tmp)
  const resolved = getComputedStyle(tmp).color
  document.body.removeChild(tmp)
  return resolved
}

function readPalette<K extends string>(
  keys: readonly K[],
  prefix: string,
): Partial<Record<K, string>> {
  const resolved = keys.flatMap((key) => {
    const hex = resolveCssVar(`${prefix}${key}`)
    return hex ? [[key, hex] as const] : []
  })
  return Object.fromEntries(resolved) as Partial<Record<K, string>>
}

export function readSyntaxPalette(): Partial<Record<SyntaxTokenKey, string>> {
  return readPalette(SYNTAX_TOKEN_KEYS, '--syntax-')
}

export function readTerminalPalette(): Partial<Record<TerminalAnsiKey, string>> {
  return readPalette(TERMINAL_ANSI_KEYS, '--terminal-')
}
