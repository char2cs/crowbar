import { colorOf } from '@/lib/native/native-palette'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'
import { isDarkMode } from '@/features/editor/palette/use-theme-version'
import {
  DEFAULT_HEADING_FONT_FAMILY,
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'

const COLOURS: readonly (readonly [token: string, variable: string])[] = [
  ['primary', '--primary'],
  ['primary-foreground', '--primary-foreground'],
  ['secondary-foreground', '--secondary-foreground'],
  ['pane-background', '--pane-chrome-bg'],
  ['surface', '--pane-background'],
  ['border', '--border'],
  ['positive', '--success'],
  ['negative', '--destructive'],
  ['warning', '--warning'],
  ['neutral', '--foreground'],
  ['muted', '--muted-foreground'],
  ['accent', '--pane-accent'],
  ['editor-selection', '--editor-selection'],
  ['brand', '--pane-accent'],
]

const SDK_FONT_NAMES: readonly (readonly [own: string, sdk: string])[] = [
  [DEFAULT_UI_FONT_FAMILY, 'Cal Sans UI'],
  [DEFAULT_MONO_FONT_FAMILY, 'Geist Mono'],
]

const DEFAULT_MONO_STACK = `'${DEFAULT_MONO_FONT_FAMILY}', ui-monospace, monospace`

const DEFAULT_HEADING_STACK = `"${DEFAULT_HEADING_FONT_FAMILY}", serif`

function underSdkNames(families: string): string {
  return SDK_FONT_NAMES.reduce(
    (held, [own, sdk]) => held.replace(new RegExp(`^(["']?)${own}\\1(?=,|$)`), `"${sdk}"`),
    families,
  )
}

export function readThemeTokens(): ThemeTokens {
  const root = document.documentElement
  const colours = COLOURS.map(([token, variable]) => [token, colorOf(root, variable)] as const)
  return {
    'theme-type': isDarkMode() ? 'dark' : 'light',
    radius: getComputedStyle(root).getPropertyValue('--radius').trim(),
    font: underSdkNames(getComputedStyle(document.body).fontFamily),
    'font-mono': underSdkNames(
      getComputedStyle(root).getPropertyValue('--editor-font-family').trim() || DEFAULT_MONO_STACK,
    ),
    'font-heading':
      getComputedStyle(root).getPropertyValue('--app-heading-font-family').trim() ||
      DEFAULT_HEADING_STACK,
    ...Object.fromEntries(colours),
    'app-ui-scale': getComputedStyle(root).getPropertyValue('--app-ui-scale').trim() || '1',
  }
}
