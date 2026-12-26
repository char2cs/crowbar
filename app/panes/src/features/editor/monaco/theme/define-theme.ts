import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { readSyntaxPalette, resolveCssVar } from '@/features/editor/palette/resolve-css-color'
import { withAlpha } from '@/lib/styling/css-color'
import type { SyntaxTokenKey } from '@/features/editor/palette/syntax-token-key'
import { SEMANTIC_TOKEN_RULES } from './semantic-tokens-legend'

const LINE_HIGHLIGHT_ALPHA = 0.08
const TRANSPARENT = '#00000000'

const THEME_MODE = { dark: 'dark', light: 'light' } as const

type ThemeMode = (typeof THEME_MODE)[keyof typeof THEME_MODE]

const TOKENS_BY_SYNTAX_KEY: Partial<Record<SyntaxTokenKey, string[]>> = {
  comment: ['comment'],
  keyword: ['keyword'],
  string: ['string'],
  number: ['number'],
  regex: ['regexp'],
  function: ['function'],
  variable: ['variable'],
  constant: ['constant'],
  type: ['type', 'class', 'interface', 'namespace'],
  tag: ['tag'],
  attribute: ['attribute.name'],
  punctuation: ['delimiter', 'delimiter.bracket'],
  operator: ['operator', 'keyword.operator'],
  property: ['keyword.json', 'string.key.json'],
}

function stripHash(value: string): string {
  return value.startsWith('#') ? value.slice(1) : value
}

interface MonacoUiTokens {
  background: string
  widgetBackground: string
  foreground: string
  selection: string
  border: string
  subtle: string
  ring: string
  error: string
}

interface MonacoThemeInput {
  mode: ThemeMode
  syntax: Partial<Record<SyntaxTokenKey, string>>
  ui: MonacoUiTokens
}

interface MonacoThemeData {
  base: 'vs' | 'vs-dark'
  inherit: true
  rules: Monaco.editor.ITokenThemeRule[]
  colors: Record<string, string>
}

function editorColors(ui: MonacoUiTokens): Record<string, string> {
  return {
    'editor.background': TRANSPARENT,
    'editor.foreground': ui.foreground,
    'editorCursor.foreground': ui.foreground,
    'editor.selectionBackground': ui.selection,
    'editor.inactiveSelectionBackground': ui.border,
    'editor.findMatchBackground': ui.selection,
    'editor.findMatchHighlightBackground': ui.border,
    focusBorder: ui.ring,
    'editor.lineHighlightBackground': withAlpha(ui.border, LINE_HIGHLIGHT_ALPHA),
    'editorLineNumber.foreground': ui.subtle,
    'editorLineNumber.activeForeground': ui.foreground,
    'editorIndentGuide.background1': ui.border,
    'editorIndentGuide.activeBackground1': ui.subtle,
    'editorWhitespace.foreground': ui.subtle,
  }
}

function widgetColors(ui: MonacoUiTokens): Record<string, string> {
  return {
    'editorWidget.background': ui.widgetBackground,
    'editorWidget.foreground': ui.foreground,
    'editorWidget.border': ui.border,
    'editorStickyScroll.background': ui.widgetBackground,
    'editorStickyScrollGutter.background': ui.widgetBackground,
    'editorSuggestWidget.background': ui.widgetBackground,
    'editorSuggestWidget.foreground': ui.foreground,
    'editorSuggestWidget.border': ui.border,
    'editorSuggestWidget.selectedBackground': ui.border,
    'input.background': ui.widgetBackground,
    'input.foreground': ui.foreground,
    'input.border': ui.border,
  }
}

function bracketColors(ui: MonacoUiTokens): Record<string, string> {
  return {
    'editorBracketHighlight.foreground1': ui.subtle,
    'editorBracketHighlight.foreground2': ui.subtle,
    'editorBracketHighlight.foreground3': ui.subtle,
    'editorBracketHighlight.foreground4': ui.subtle,
    'editorBracketHighlight.foreground5': ui.subtle,
    'editorBracketHighlight.foreground6': ui.subtle,
    'editorBracketHighlight.unexpectedBracket.foreground': ui.error,
  }
}

function chromeColors(ui: MonacoUiTokens): Record<string, string> {
  return {
    'editorGutter.background': TRANSPARENT,
    'minimap.background': TRANSPARENT,
    'minimapSlider.background': ui.border,
    'minimapSlider.hoverBackground': ui.subtle,
    'minimapSlider.activeBackground': ui.subtle,
    'editorOverviewRuler.background': TRANSPARENT,
    'editorOverviewRuler.border': ui.border,
    'scrollbar.shadow': TRANSPARENT,
    'scrollbarSlider.background': ui.border,
    'scrollbarSlider.hoverBackground': ui.subtle,
    'scrollbarSlider.activeBackground': ui.subtle,
  }
}

function buildThemeColors(ui: MonacoUiTokens): Record<string, string> {
  return {
    ...editorColors(ui),
    ...widgetColors(ui),
    ...bracketColors(ui),
    ...chromeColors(ui),
  }
}

function buildThemeRules(syntax: MonacoThemeInput['syntax']): Monaco.editor.ITokenThemeRule[] {
  const tokenRules = Object.entries(TOKENS_BY_SYNTAX_KEY).flatMap(([key, tokens]) => {
    const color = syntax[key as SyntaxTokenKey]
    return color ? tokens.map((token) => ({ token, foreground: stripHash(color) })) : []
  })
  const semanticRules = SEMANTIC_TOKEN_RULES.flatMap(([token, key]) => {
    const color = syntax[key]
    return color ? [{ token, foreground: stripHash(color) }] : []
  })
  return [...tokenRules, ...semanticRules]
}

function buildMonacoThemeData(input: MonacoThemeInput): MonacoThemeData {
  const { mode, syntax, ui } = input
  return {
    base: mode === THEME_MODE.dark ? 'vs-dark' : 'vs',
    inherit: true,
    rules: buildThemeRules(syntax),
    colors: buildThemeColors(ui),
  }
}

function pick(mode: ThemeMode, dark: string, light: string): string {
  return mode === THEME_MODE.dark ? dark : light
}

function readUiTokens(mode: ThemeMode): MonacoUiTokens {
  return {
    background: TRANSPARENT,
    widgetBackground: resolveCssVar('--background') ?? pick(mode, '#1f1f1f', '#ffffff'),
    foreground: resolveCssVar('--foreground') ?? pick(mode, '#f5f5f5', '#1f1f1f'),
    selection:
      resolveCssVar('--editor-selection') ??
      resolveCssVar('--accent') ??
      pick(mode, '#33445566', '#6a9bcc4d'),
    border: resolveCssVar('--border') ?? pick(mode, '#2a2a2a', '#e4e7ec'),
    subtle: resolveCssVar('--muted-foreground') ?? pick(mode, '#888888', '#787d86'),
    ring: resolveCssVar('--ring') ?? pick(mode, '#888888', '#9aa0a6'),
    error: resolveCssVar('--destructive') ?? pick(mode, '#e5484d', '#c0392b'),
  }
}

function toMonacoThemeName(mode: ThemeMode): string {
  return mode === THEME_MODE.dark ? 'crowbar-dark' : 'crowbar-light'
}

function resolveThemeMode(themeId: string): ThemeMode {
  const isDark =
    typeof document !== 'undefined'
      ? document.documentElement.classList.contains('dark')
      : !themeId.includes('light')
  return isDark ? THEME_MODE.dark : THEME_MODE.light
}

export function defineMonacoTheme(themeId: string): string {
  const mode = resolveThemeMode(themeId)
  const data = buildMonacoThemeData({
    mode,
    syntax: readSyntaxPalette(),
    ui: readUiTokens(mode),
  })
  const name = toMonacoThemeName(mode)
  monacoEditor.defineTheme(name, data)
  return name
}
