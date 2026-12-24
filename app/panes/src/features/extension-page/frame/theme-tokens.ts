import { colorOf } from '@/lib/native/native-palette'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'
import { isDarkMode } from '@/features/editor/palette/use-theme-version'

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

export function readThemeTokens(): ThemeTokens {
  const root = document.documentElement
  const colours = COLOURS.map(([token, variable]) => [token, colorOf(root, variable)] as const)
  return {
    'theme-type': isDarkMode() ? 'dark' : 'light',
    radius: getComputedStyle(root).getPropertyValue('--radius').trim(),
    font: getComputedStyle(document.body).fontFamily,
    ...Object.fromEntries(colours),
  }
}
