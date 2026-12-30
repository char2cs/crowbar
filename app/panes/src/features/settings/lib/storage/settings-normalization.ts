import { themeRegistry } from '@/extensions/theme-registry'
import { normalizeFileTreeDensity } from '@/features/file-explorer/lib/row/file-tree-density'
import { getDefaultSetting } from '@/features/settings/config/default-settings'
import {
  DEFAULT_HEADING_FONT_FAMILY,
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import { normalizeConfiguredFontFamily } from '@/features/settings/lib/font/font-family-resolution'
import { normalizeMarkdownFontSize } from '@/features/settings/lib/appearance/markdown-font-size'
import { normalizeUiFontSize } from '@/features/settings/lib/appearance/ui-font-size'
import { SYSTEM } from '@/features/settings/lib/appearance/system-theme'
import type { ThemeMode } from '@/features/settings/types/theme-mode'
import type { SearchEngine } from '@/features/settings/types/search-engine'
import type { Settings } from '@/features/settings/types/settings'
import { roundToTenth } from '@/lib/styling/round-to-tenth'

type RenderWhitespaceMode = Settings['renderWhitespace']
type ThemeId = Settings['theme']

const LEGACY_TERMINAL_LINE_HEIGHT_DEFAULT = 1.2
const TERMINAL_LINE_HEIGHT_DEFAULT = 1
const EDITOR_LINE_HEIGHT_MIN = 1
const EDITOR_LINE_HEIGHT_MAX = 2
const EDITOR_LINE_HEIGHT_FALLBACK = 1.4
const FILE_TREE_INDENT_SIZE_FALLBACK = 20
const SEARCH_ENGINES: readonly SearchEngine[] = ['duckduckgo', 'google', 'bing', 'brave', 'custom']
const BROWSER_ZOOM_MIN = 50
const BROWSER_ZOOM_MAX = 300
const FILE_TREE_INDENT_SIZE_MIN = 8
const FILE_TREE_INDENT_SIZE_MAX = 32
const RENDER_WHITESPACE_MODES: readonly string[] = [
  'none',
  'boundary',
  'trailing',
  'all',
] as const satisfies readonly RenderWhitespaceMode[]
const REMOVED_STATIC_GEIST_MONO = /^(\s*)(['"]?)Geist Mono\2(\s*(?:,|$))/i

function normalizeMonoFontFamily(fontFamily: string): string {
  return normalizeConfiguredFontFamily(fontFamily, DEFAULT_MONO_FONT_FAMILY).replace(
    REMOVED_STATIC_GEIST_MONO,
    '$1$2Geist Mono Variable$2$3',
  )
}

function normalizeEditorLineHeight(value: number): number {
  if (!Number.isFinite(value)) return EDITOR_LINE_HEIGHT_FALLBACK

  const snapped = roundToTenth(value)
  return Math.min(EDITOR_LINE_HEIGHT_MAX, Math.max(EDITOR_LINE_HEIGHT_MIN, snapped))
}

function normalizeFileTreeIndentSize(value: number): number {
  if (!Number.isFinite(value)) return FILE_TREE_INDENT_SIZE_FALLBACK

  const snapped = Math.round(value)
  return Math.min(FILE_TREE_INDENT_SIZE_MAX, Math.max(FILE_TREE_INDENT_SIZE_MIN, snapped))
}

function normalizeTheme(value: unknown): ThemeId {
  if (typeof value === 'string' && themeRegistry.getTheme(value)) return value

  return getDefaultSetting('theme')
}

function normalizeBooleanSetting(fallback: () => boolean): (value: unknown) => boolean {
  return (value) => (typeof value === 'boolean' ? value : fallback())
}

function normalizeTabListScope(value: unknown): Settings['tabListScope'] {
  return value === 'all' || value === 'project' ? value : getDefaultSetting('tabListScope')
}

function normalizeBrowserZoom(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) return getDefaultSetting('browserZoom')
  return Math.min(BROWSER_ZOOM_MAX, Math.max(BROWSER_ZOOM_MIN, Math.round(value)))
}

function normalizeBrowserSearchEngine(value: unknown): Settings['browserSearchEngine'] {
  const known = SEARCH_ENGINES.find((engine) => engine === value)
  return known ?? getDefaultSetting('browserSearchEngine')
}

function isRenderWhitespaceMode(value: unknown): value is RenderWhitespaceMode {
  return typeof value === 'string' && RENDER_WHITESPACE_MODES.includes(value)
}

function normalizeRenderWhitespace(value: unknown): RenderWhitespaceMode {
  return isRenderWhitespaceMode(value) ? value : 'none'
}

function normalizeTerminalLineHeight(value: unknown): unknown {
  return value === LEGACY_TERMINAL_LINE_HEIGHT_DEFAULT ? TERMINAL_LINE_HEIGHT_DEFAULT : value
}

function normalizeThemeMode(value: unknown): ThemeMode {
  const valid: string[] = ['light', 'dark', SYSTEM]
  return (valid.includes(value as string) ? value : SYSTEM) as ThemeMode
}

const NORMALIZERS = {
  uiFontSize: (value) => normalizeUiFontSize(value as number),
  markdownFontSize: normalizeMarkdownFontSize,
  fontFamily: (value) => normalizeMonoFontFamily(value as string),
  terminalFontFamily: (value) => normalizeMonoFontFamily(value as string),
  uiFontFamily: (value) => normalizeConfiguredFontFamily(value as string, DEFAULT_UI_FONT_FAMILY),
  headingFontFamily: (value) =>
    normalizeConfiguredFontFamily(value as string, DEFAULT_HEADING_FONT_FAMILY),
  terminalLineHeight: normalizeTerminalLineHeight,
  editorLineHeight: (value) => normalizeEditorLineHeight(value as number),
  renderWhitespace: normalizeRenderWhitespace,
  fileTreeIndentSize: (value) => normalizeFileTreeIndentSize(value as number),
  fileTreeDensity: (value) => normalizeFileTreeDensity(value as string),
  browserZoom: normalizeBrowserZoom,
  browserSearchEngine: normalizeBrowserSearchEngine,
  theme: normalizeTheme,
  chatIsDefaultPresentation: normalizeBooleanSetting(() =>
    getDefaultSetting('chatIsDefaultPresentation'),
  ),
  chatSplitPresentationEnabled: normalizeBooleanSetting(() =>
    getDefaultSetting('chatSplitPresentationEnabled'),
  ),
  tabListScope: normalizeTabListScope,
  sidebarPosition: () => getDefaultSetting('sidebarPosition'),
} satisfies Partial<Record<keyof Settings, (value: unknown) => unknown>>

type NormalizedKey = keyof typeof NORMALIZERS

const NORMALIZED_KEYS = Object.keys(NORMALIZERS) as NormalizedKey[]

export function normalizeSettings(settings: Settings): Settings {
  const normalizedSettings: Record<string, unknown> = { ...settings }
  for (const key of NORMALIZED_KEYS) {
    normalizedSettings[key] = NORMALIZERS[key](normalizedSettings[key])
  }
  const result = normalizedSettings as unknown as Settings

  if (!result.themeMode) {
    result.themeMode = result.syncSystemTheme ? SYSTEM : 'light'
  }

  return result
}

function isNormalizedKey(key: keyof Settings): key is NormalizedKey {
  return key in NORMALIZERS
}

export function normalizeSettingValue<K extends keyof Settings>(
  key: K,
  value: Settings[K],
): Settings[K] {
  if (key === 'themeMode') return normalizeThemeMode(value) as Settings[K]
  if (!isNormalizedKey(key)) return value
  return NORMALIZERS[key](value) as Settings[K]
}
