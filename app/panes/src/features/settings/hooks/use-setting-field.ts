import { getDefaultSetting, useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'

export function useSettingField<K extends keyof Settings>(key: K) {
  const value = useSettingsStore((s) => s.settings[key])
  const updateSetting = useSettingsStore((s) => s.updateSetting)
  const defaultValue = getDefaultSetting(key)
  return {
    value,
    set: (next: Settings[K]) => updateSetting(key, next),
    reset: () => updateSetting(key, defaultValue),
    canReset: value !== defaultValue,
  }
}
