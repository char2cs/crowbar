import type { PaneClient } from '@/sdk/pane/pane-client'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const THEME_TYPE_TOKEN = 'theme-type'

function applyTokens(tokens: ThemeTokens): void {
  const { updateSetting } = useSettingsStore.getState()
  const themeType = tokens[THEME_TYPE_TOKEN]
  if (themeType === 'light' || themeType === 'dark') void updateSetting('themeMode', themeType)
}

export function followShellAppearance(client: Pick<PaneClient, 'onTheme'>): () => void {
  return client.onTheme(applyTokens)
}
