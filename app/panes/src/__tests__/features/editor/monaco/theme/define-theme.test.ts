import { afterEach, describe, expect, it, vi } from 'vitest'

const monaco = vi.hoisted(() => ({ defineTheme: vi.fn() }))
vi.mock('monaco-editor/esm/vs/editor/editor.api.js', () => ({
  editor: { defineTheme: monaco.defineTheme },
}))

const css = vi.hoisted(() => ({
  syntax: {} as Record<string, string>,
  vars: {} as Record<string, string>,
}))
vi.mock('@/features/editor/palette/resolve-css-color', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/editor/palette/resolve-css-color')>()),
  readSyntaxPalette: () => css.syntax,
  resolveCssVar: (name: string) => css.vars[name] ?? null,
}))

import { defineMonacoTheme } from '@/features/editor/monaco/theme/define-theme'

const SYNTAX = {
  keyword: '#d97757',
  string: '#a3c585',
  function: '#6fb0e0',
  comment: '#999999',
}

const UI = {
  background: '#00000000',
  widgetBackground: '#1f1f1f',
  foreground: '#f5f5f5',
  selection: '#33445566',
  border: '#2a2a2a',
  subtle: '#888888',
  ring: '#778899',
  error: '#e5484d',
}

interface ThemeData {
  base: string
  rules: { token: string; foreground?: string }[]
  colors: Record<string, string>
}

function buildMonacoThemeData(input: {
  isDark: boolean
  syntax: Record<string, string>
  ui: typeof UI
}): ThemeData {
  css.syntax = input.syntax
  css.vars = {
    '--background': input.ui.widgetBackground,
    '--foreground': input.ui.foreground,
    '--editor-selection': input.ui.selection,
    '--border': input.ui.border,
    '--muted-foreground': input.ui.subtle,
    '--ring': input.ui.ring,
    '--destructive': input.ui.error,
  }
  document.documentElement.classList.toggle('dark', input.isDark)
  defineMonacoTheme('any')
  return monaco.defineTheme.mock.lastCall?.[1] as ThemeData
}

afterEach(() => {
  document.documentElement.classList.remove('dark')
  monaco.defineTheme.mockClear()
})

const FULL_SEMANTIC_SYNTAX = {
  keyword: '#d97757',
  function: '#6fb0e0',
  type: '#c4a6dd',
  property: '#cfc9bd',
  operator: '#999999',
  punctuation: '#999999',
  attribute: '#d6a95c',
}

const READONLY_SYNTAX = { variable: '#aaaaaa', constant: '#bb5555' }

function darkTheme(syntax: Record<string, string> = SYNTAX): ThemeData {
  return buildMonacoThemeData({ isDark: true, syntax, ui: UI })
}

function foreground(rules: ThemeData['rules'], token: string): string | undefined {
  return rules.find((r) => r.token === token)?.foreground
}

describe('defineMonacoTheme', () => {
  it.each([
    [true, 'vs-dark'],
    [false, 'vs'],
  ])('with dark=%s uses the %s base', (isDark, base) => {
    expect(buildMonacoThemeData({ isDark, syntax: SYNTAX, ui: UI }).base).toBe(base)
  })

  it.each([
    ['keyword', SYNTAX, 'd97757'],
    ['function', FULL_SEMANTIC_SYNTAX, '6fb0e0'],
    ['type', FULL_SEMANTIC_SYNTAX, 'c4a6dd'],
    ['property', FULL_SEMANTIC_SYNTAX, 'cfc9bd'],
    ['method', FULL_SEMANTIC_SYNTAX, '6fb0e0'],
    ['decorator', FULL_SEMANTIC_SYNTAX, 'd6a95c'],
    ['attribute', FULL_SEMANTIC_SYNTAX, 'd6a95c'],
    ['variable', READONLY_SYNTAX, 'aaaaaa'],
    ['variable.readonly', READONLY_SYNTAX, 'bb5555'],
    ['enumMember', READONLY_SYNTAX, 'bb5555'],
  ])('gives the %s token its palette colour without the leading #', (token, syntax, expected) => {
    expect(foreground(darkTheme(syntax).rules, token)).toBe(expected)
  })

  it('skips tokens that are missing from the palette (no crash)', () => {
    const { rules } = darkTheme({ keyword: '#d97757' })
    expect(foreground(rules, 'string')).toBeUndefined()
    expect(foreground(rules, 'keyword')).toBe('d97757')
  })

  it.each([
    ['editor.background', '#00000000'],
    ['editor.foreground', UI.foreground],
    ['editor.findMatchBackground', UI.selection],
    ['focusBorder', UI.ring],
    ['editorBracketHighlight.foreground1', UI.subtle],
    ['editorBracketHighlight.foreground6', UI.subtle],
    ['editorBracketHighlight.unexpectedBracket.foreground', UI.error],
    ['editorStickyScroll.background', UI.widgetBackground],
    ['editorStickyScrollGutter.background', UI.widgetBackground],
  ])('sets %s from the UI tokens', (key, expected) => {
    expect(darkTheme().colors[key]).toBe(expected)
  })

  it('makes the current-line highlight a subtle wash, not a solid block', () => {
    const lineHighlight = darkTheme().colors['editor.lineHighlightBackground']
    expect(lineHighlight.slice(0, 7)).toBe(UI.border.slice(0, 7))
    expect(lineHighlight).toHaveLength(9)
    expect(lineHighlight.slice(7)).not.toBe('ff')
  })
})
