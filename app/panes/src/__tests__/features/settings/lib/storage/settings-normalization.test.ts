import { describe, expect, it } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import {
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import {
  normalizeSettings,
  normalizeSettingValue,
} from '@/features/settings/lib/storage/settings-normalization'
import type { Settings } from '@/features/settings/types/state/settings'

const valueCases: [keyof Settings, unknown, unknown][] = [
  ['fontFamily', 'JetBrains Mono', 'JetBrains Mono'],
  ['terminalFontFamily', 'JetBrains Mono', 'JetBrains Mono'],
  ['uiFontFamily', 'Geist Sans', 'Geist Sans'],
  ['terminalFontFamily', "'Geist Mono'", "'Geist Mono Variable'"],
  ['fontFamily', 'Geist Mono Variable', 'Geist Mono Variable'],
  ['fontFamily', '   ', DEFAULT_MONO_FONT_FAMILY],
  ['uiFontFamily', '   ', DEFAULT_UI_FONT_FAMILY],
  ['terminalLineHeight', 1.2, 1],
  ['editorLineHeight', 0.6, 1],
  ['editorLineHeight', 2.6, 2],
  ['editorLineHeight', 1.34, 1.3],
  ['fileTreeIndentSize', 2, 8],
  ['fileTreeIndentSize', 40, 32],
  ['fileTreeIndentSize', 13.6, 14],
  ['fileTreeDensity', 'compact', 'compact'],
  ['fileTreeDensity', 'dense', 'default'],
  ['themeMode', 'invalid', 'system'],
  ['browserZoom', 10, 50],
  ['browserZoom', 900, 300],
  ['browserZoom', 125.4, 125],
  ['browserZoom', Number.NaN, 100],
  ['sidebarFollowsFocus', 'yes', false],
  ['sidebarFollowsFocus', true, true],
  ['tabListScope', 'everything', 'project'],
  ['tabListScope', 'all', 'all'],
  ['theme', 'terra', 'crowbar'],
  ['theme', 'zen', 'crowbar'],
  ['theme', 'frosted', 'frosted'],
]

const snapshotCases: [string, Partial<Record<keyof Settings, unknown>>, Partial<Settings>][] = [
  [
    'keeps configured font settings that may exist on the system',
    { fontFamily: '"JetBrains Mono"', terminalFontFamily: 'JetBrains Mono, monospace' },
    { fontFamily: '"JetBrains Mono"', terminalFontFamily: 'JetBrains Mono, monospace' },
  ],
  [
    'maps the removed static Geist Mono to the bundled variable cut',
    { fontFamily: 'Geist Mono', terminalFontFamily: '"Geist Mono", Menlo, monospace' },
    {
      fontFamily: 'Geist Mono Variable',
      terminalFontFamily: '"Geist Mono Variable", Menlo, monospace',
    },
  ],
  [
    'migrates the old terminal line-height default',
    { terminalLineHeight: 1.2 },
    { terminalLineHeight: 1 },
  ],
  [
    'derives system themeMode from syncSystemTheme true',
    { themeMode: undefined, syncSystemTheme: true },
    { themeMode: 'system' },
  ],
  [
    'derives light themeMode from syncSystemTheme false',
    { themeMode: undefined, syncSystemTheme: false },
    { themeMode: 'light' },
  ],
  ['preserves an existing themeMode', { themeMode: 'dark' }, { themeMode: 'dark' }],
  [
    'resolves unknown search engine and zoom to defaults',
    { browserSearchEngine: 'altavista', browserZoom: 'big' },
    { browserSearchEngine: 'duckduckgo', browserZoom: 100 },
  ],
  [
    'keeps an explicit sidebarFollowsFocus',
    { sidebarFollowsFocus: true },
    { sidebarFollowsFocus: true },
  ],
  ['coerces an unknown theme id', { theme: 'terra' }, { theme: 'crowbar' }],
  ['coerces a non-string theme', { theme: undefined }, { theme: 'crowbar' }],
  ['keeps a registered theme id', { theme: 'frosted' }, { theme: 'frosted' }],
]

describe('settings normalization', () => {
  it.each(valueCases)('normalizes %s %j to %j on write', (key, input, expected) => {
    expect(normalizeSettingValue(key, input as never)).toBe(expected)
  })

  it.each(snapshotCases)('%s', (_name, patch, expected) => {
    const normalized = normalizeSettings({ ...getDefaultSettingsSnapshot(), ...patch } as Settings)

    expect(normalized).toMatchObject(expected)
  })

  it('turns sidebarFollowsFocus off when a profile carries no value', () => {
    const { sidebarFollowsFocus: _omitted, ...older } = getDefaultSettingsSnapshot()

    expect(normalizeSettings(older as Settings).sidebarFollowsFocus).toBe(false)
  })
})
