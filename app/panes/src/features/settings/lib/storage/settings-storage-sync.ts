import { defaultSettings, getDefaultSetting } from '@/features/settings/config/default-settings'
import { applySettingSideEffect } from '@/features/settings/lib/shell/settings-effects'
import { normalizeSettingValue } from '@/features/settings/lib/storage/settings-normalization'
import {
  STORAGE_PREFIX,
  mergeStoredSetting,
} from '@/features/settings/lib/storage/settings-persistence'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'

function parse(raw: string | null): unknown {
  if (raw === null) return null
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

function settingKeyOf(event: StorageEvent): keyof Settings | null {
  if (!event.key?.startsWith(STORAGE_PREFIX)) return null
  const key = event.key.slice(STORAGE_PREFIX.length)
  return key in defaultSettings ? (key as keyof Settings) : null
}

function resolveStoredValue(key: keyof Settings, raw: string | null): Settings[keyof Settings] {
  const stored = parse(raw)
  const fallback = getDefaultSetting(key)
  const merged = stored === null ? fallback : mergeStoredSetting(fallback, stored)
  return normalizeSettingValue(key, merged as Settings[typeof key])
}

function handleStorage(event: StorageEvent): void {
  const key = settingKeyOf(event)
  if (!key) return
  const value = resolveStoredValue(key, event.newValue)
  useSettingsStore.setState((s) => {
    ;(s.settings as Record<keyof Settings, unknown>)[key] = value
  })
  applySettingSideEffect(key, value, () => useSettingsStore.getState().settings)
}

export function startSettingsStorageSync(win: Window = window): () => void {
  win.addEventListener('storage', handleStorage)
  return () => win.removeEventListener('storage', handleStorage)
}
