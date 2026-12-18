import { afterEach, describe, expect, it, vi } from 'vitest'
import { renderHook } from '@testing-library/react'
import {
  readTerminalThemePayload,
  useTerminalTheme,
} from '@/features/terminal/hooks/xterm/use-terminal-theme'

const css = vi.hoisted(() => ({
  vars: {} as Record<string, string>,
  ansi: {} as Record<string, string>,
}))

vi.mock('@/features/editor/theme/resolve-css-color', () => ({
  readTerminalPalette: () => css.ansi,
  resolveCssVar: (name: string) => css.vars[name] ?? null,
}))

const ANSI = {
  black: '#1f1f1f',
  red: '#d97757',
  green: '#a3c585',
  yellow: '#d6a95c',
  blue: '#6fb0e0',
  magenta: '#c4a6dd',
  cyan: '#5fbcc4',
  white: '#999999',
  'bright-black': '#999999',
  'bright-red': '#d97757',
  'bright-green': '#a3c585',
  'bright-yellow': '#d6a95c',
  'bright-blue': '#6fb0e0',
  'bright-magenta': '#c4a6dd',
  'bright-cyan': '#5fbcc4',
  'bright-white': '#f5f5f5',
}

css.ansi = ANSI

const UI_VARS = {
  '--foreground': '#f5f5f5',
  '--app-scrollbar-thumb': '#8080806b',
  '--app-scrollbar-thumb-hover': '#80808094',
}

function terminalTheme() {
  return renderHook(() => useTerminalTheme()).result.current.getTerminalTheme()
}

afterEach(() => {
  css.vars = {}
  document.documentElement.classList.remove('dark')
})

describe('useTerminalTheme', () => {
  it.each([
    ['red', '#d97757'],
    ['brightWhite', '#f5f5f5'],
    ['background', '#00000000'],
    ['foreground', '#f5f5f5'],
    ['selectionBackground', 'rgba(245, 245, 245, 0.25)'],
    ['scrollbarSliderBackground', '#8080806b'],
    ['scrollbarSliderHoverBackground', '#80808094'],
    ['scrollbarSliderActiveBackground', '#80808094'],
  ] as const)('maps the ui tokens onto the xterm %s as %s', (field, expected) => {
    css.vars = UI_VARS
    expect(terminalTheme()[field]).toBe(expected)
  })
})

describe('readTerminalThemePayload', () => {
  it.each([
    ['reports the resolved colours and the dark flag to the daemon', '#101014', '#e8e8e8', true],
    [
      'carries the light polarity independently of the resolved colours',
      '#ffffff',
      '#111111',
      false,
    ],
  ])('%s', (_case, background, foreground, dark) => {
    css.vars = { '--background': background, '--foreground': foreground }
    if (dark) document.documentElement.classList.add('dark')
    expect(readTerminalThemePayload()).toEqual({ background, foreground, dark })
  })

  it('falls back to sane opaque defaults when the vars are unresolved', () => {
    const payload = readTerminalThemePayload()
    expect(payload.dark).toBe(false)
    expect(payload.background).toMatch(/^#[0-9a-f]{6}$/i)
    expect(payload.foreground).toMatch(/^#[0-9a-f]{6}$/i)
  })
})
