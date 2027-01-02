import type { PaneClient } from '@/sdk/pane/pane-client'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'

type ThemeSource = Pick<PaneClient, 'onTheme'>

const SHARED: readonly string[] = [
  'theme-type',
  'primary',
  'primary-foreground',
  'secondary-foreground',
  'pane-background',
  'surface',
  'raised',
  'editor-selection',
  'brand',
]

function sharedOf(tokens: ThemeTokens): ThemeTokens {
  return Object.fromEntries(Object.entries(tokens).filter(([name]) => SHARED.includes(name)))
}

export function sharedTheme(client: ThemeSource): ThemeSource {
  return { onTheme: (listener) => client.onTheme((tokens) => listener(sharedOf(tokens))) }
}
