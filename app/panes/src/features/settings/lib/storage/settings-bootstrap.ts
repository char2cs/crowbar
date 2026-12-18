import { defaultSettings } from '@/features/settings/config/default-settings'
import { hasWindow } from '@/features/settings/lib/shell/browser-environment'
import { applySettingsSideEffects } from '@/features/settings/lib/shell/settings-effects'
import { normalizeSettings } from '@/features/settings/lib/storage/settings-normalization'
import {
  loadPersistedSettings,
  persistStoredSettings,
} from '@/features/settings/lib/storage/settings-persistence'
import { DARK, getSystemThemePreference } from '@/features/settings/lib/appearance/system-theme'
import type { Settings } from '@/features/settings/types/state/settings'

function resolveSystemTheme(settings: Settings): string {
  return getSystemThemePreference() === DARK ? settings.autoThemeDark : settings.autoThemeLight
}

async function resolveInitialSettings(): Promise<Settings> {
  if (!hasWindow()) return defaultSettings

  const loadedSettings = loadPersistedSettings()

  if (loadedSettings.syncSystemTheme || !loadedSettings.theme) {
    loadedSettings.theme = resolveSystemTheme(loadedSettings)
  }

  return normalizeSettings(loadedSettings)
}

export async function initializeSettingsState(
  applySettings: (settings: Settings) => void,
): Promise<Settings> {
  try {
    const normalizedSettings = await resolveInitialSettings()
    applySettingsSideEffects(normalizedSettings)
    applySettings(normalizedSettings)
    persistStoredSettings(normalizedSettings)
    return normalizedSettings
  } catch (error) {
    console.error('Failed to initialize settings:', error)
    return defaultSettings
  }
}
