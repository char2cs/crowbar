import { useCallback } from 'react'
import { readTerminalPalette, resolveCssVar } from '@/features/editor/palette/resolve-css-color'
import type { TerminalAnsiKey } from '@/features/editor/palette/terminal-ansi-key'

interface TerminalTheme {
  background: string
  foreground: string
  cursor: string
  cursorAccent: string
  selectionBackground: string
  selectionForeground: string
  black: string
  red: string
  green: string
  yellow: string
  blue: string
  magenta: string
  cyan: string
  white: string
  brightBlack: string
  brightRed: string
  brightGreen: string
  brightYellow: string
  brightBlue: string
  brightMagenta: string
  brightCyan: string
  brightWhite: string
  scrollbarSliderBackground: string
  scrollbarSliderHoverBackground: string
  scrollbarSliderActiveBackground: string
}

interface TerminalUiTokens {
  foreground: string
  cursor: string
  scrollbarThumb: string
  scrollbarThumbHover: string
}

const ANSI_FALLBACK = '#808080'
const HEX_RADIX = 16
const RGB_HEX_LENGTH = 6
const HEX_PAIR = 2
const FOREGROUND_VAR = '--foreground'

const DARK_FALLBACK = { background: '#141413', foreground: '#f5f5f5' }
const LIGHT_FALLBACK = { background: '#faf9f5', foreground: '#141413' }

const ANSI_KEYS: TerminalAnsiKey[] = [
  'black',
  'red',
  'green',
  'yellow',
  'blue',
  'magenta',
  'cyan',
  'white',
  'bright-black',
  'bright-red',
  'bright-green',
  'bright-yellow',
  'bright-blue',
  'bright-magenta',
  'bright-cyan',
  'bright-white',
]

function camel(key: TerminalAnsiKey): keyof TerminalTheme {
  return key.replace(/-([a-z])/g, (_, c) => c.toUpperCase()) as keyof TerminalTheme
}

function channel(hex: string, index: number): number {
  const start = index * HEX_PAIR
  return Number.parseInt(hex.slice(start, start + HEX_PAIR), HEX_RADIX)
}

function withAlpha(hex: string, alpha: number): string {
  const h = hex.replace('#', '').slice(0, RGB_HEX_LENGTH)
  return `rgba(${channel(h, 0)}, ${channel(h, 1)}, ${channel(h, 2)}, ${alpha})`
}

function buildTerminalTheme(
  ansi: Partial<Record<TerminalAnsiKey, string>>,
  ui: TerminalUiTokens,
): TerminalTheme {
  const theme = {
    background: '#00000000',
    foreground: ui.foreground,
    cursor: ui.cursor,
    cursorAccent: '#00000000',
    selectionBackground: withAlpha(ui.cursor, 0.25),
    selectionForeground: ui.foreground,
    scrollbarSliderBackground: ui.scrollbarThumb,
    scrollbarSliderHoverBackground: ui.scrollbarThumbHover,
    scrollbarSliderActiveBackground: ui.scrollbarThumbHover,
  } as TerminalTheme

  for (const key of ANSI_KEYS) theme[camel(key)] = ansi[key] ?? ANSI_FALLBACK
  return theme
}

function isDarkTheme(): boolean {
  return typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
}

function readUiTokens(): TerminalUiTokens {
  const fallback = isDarkTheme() ? DARK_FALLBACK : LIGHT_FALLBACK
  return {
    foreground: resolveCssVar(FOREGROUND_VAR) ?? fallback.foreground,
    cursor: resolveCssVar(FOREGROUND_VAR) ?? fallback.foreground,
    scrollbarThumb: resolveCssVar('--app-scrollbar-thumb') ?? '#8080806b',
    scrollbarThumbHover: resolveCssVar('--app-scrollbar-thumb-hover') ?? '#80808094',
  }
}

interface TerminalThemePayload {
  background: string
  foreground: string
  dark: boolean
}

export function readTerminalThemePayload(): TerminalThemePayload {
  const dark = isDarkTheme()
  const fallback = dark ? DARK_FALLBACK : LIGHT_FALLBACK
  return {
    background: resolveCssVar('--background') ?? fallback.background,
    foreground: resolveCssVar(FOREGROUND_VAR) ?? fallback.foreground,
    dark,
  }
}

export function useTerminalTheme() {
  const getTerminalTheme = useCallback(
    (): TerminalTheme => buildTerminalTheme(readTerminalPalette(), readUiTokens()),
    [],
  )
  return { getTerminalTheme }
}
