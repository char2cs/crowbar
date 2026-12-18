import {
  defaultSettings,
  getDefaultSettingsSnapshot,
} from '@/features/settings/config/default-settings'
import { DebouncedSettingsWriter } from '@/features/settings/lib/storage/debounced-settings-writer'
import type { Settings } from '@/features/settings/types/state/settings'

export const STORAGE_PREFIX = 'crowbar:settings:'

function readKey(key: string): unknown {
  try {
    const raw = localStorage.getItem(STORAGE_PREFIX + key)
    return raw === null ? null : JSON.parse(raw)
  } catch {
    return null
  }
}

function isObjectSetting(value: unknown): value is object {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function mergeStoredSetting(fallback: unknown, stored: unknown): unknown {
  return isObjectSetting(fallback) ? { ...fallback, ...(stored as object) } : stored
}

export function loadPersistedSettings(): Settings {
  const loaded = getDefaultSettingsSnapshot()
  for (const key of Object.keys(defaultSettings) as Array<keyof Settings>) {
    const stored = readKey(key)
    if (stored === null || stored === undefined) continue
    const fallback = defaultSettings[key]
    const value = mergeStoredSetting(fallback, stored)
    ;(loaded as Record<keyof Settings, unknown>)[key] = value
  }
  return loaded
}

function persistSetting(key: string, value: unknown): void {
  try {
    localStorage.setItem(STORAGE_PREFIX + key, JSON.stringify(value))
  } catch (error) {
    console.warn('Failed to persist setting:', key, error)
  }
}

export function persistSettings(settings: Partial<Settings>): void {
  for (const [key, value] of Object.entries(settings)) persistSetting(key, value)
}

export function persistStoredSettings(settings: Settings): void {
  const stored = (Object.keys(settings) as Array<keyof Settings>).filter(
    (key) => readKey(key) !== null,
  )
  persistSettings(Object.fromEntries(stored.map((key) => [key, settings[key]])))
}

const debouncedWriter = new DebouncedSettingsWriter(persistSettings)

export function persistSettingsDebounced(settings: Partial<Settings>): void {
  debouncedWriter.schedule(settings)
}
