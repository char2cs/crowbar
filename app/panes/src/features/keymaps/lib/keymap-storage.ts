import { DEFAULT_PRESET_ID, isKeymapPresetId } from '@/features/keymaps/defaults/keybinding-presets'
import type { KeymapOverrides } from '@/features/keymaps/types/preset/keymap-overrides'
import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'

const STORAGE_PREFIX = 'crowbar:settings:'
export const PRESET_KEY = STORAGE_PREFIX + 'keybindingPreset'
export const OVERRIDES_KEY = STORAGE_PREFIX + 'keybindingUserOverrides'

export function isChordMap(value: unknown): value is KeymapOverrides {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}

export function readPreset(): KeymapPresetId {
  try {
    const raw = localStorage.getItem(PRESET_KEY)
    if (raw === null) return DEFAULT_PRESET_ID
    const parsed: unknown = JSON.parse(raw)
    return isKeymapPresetId(parsed) ? parsed : DEFAULT_PRESET_ID
  } catch {
    return DEFAULT_PRESET_ID
  }
}

export function readOverrides(): KeymapOverrides {
  try {
    const raw = localStorage.getItem(OVERRIDES_KEY)
    if (raw === null) return {}
    const parsed: unknown = JSON.parse(raw)
    return isChordMap(parsed) ? parsed : {}
  } catch {
    return {}
  }
}

export function persist(key: string, value: unknown): void {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch (error) {
    console.warn('Failed to persist keymap state:', key, error)
  }
}
