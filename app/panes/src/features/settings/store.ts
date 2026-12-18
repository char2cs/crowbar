import { create } from 'zustand'
import { combine } from 'zustand/middleware'
import { immer } from 'zustand/middleware/immer'
import {
  getDefaultSetting,
  getDefaultSettingsSnapshot,
} from '@/features/settings/config/default-settings'
import {
  applySettingSideEffect,
  applySettingsSideEffects,
  applyTypographySettings,
} from '@/features/settings/lib/shell/settings-effects'
import {
  resolveShellSettings,
  writeSettingToShell,
} from '@/features/settings/lib/shell/shell-settings'
import { initializeSettingsState } from '@/features/settings/lib/storage/settings-bootstrap'
import { normalizeSettingValue } from '@/features/settings/lib/storage/settings-normalization'
import {
  persistSettings,
  persistSettingsDebounced,
} from '@/features/settings/lib/storage/settings-persistence'
import { parseSettingsImportJson } from '@/features/settings/lib/transfer/settings-import-export'
import { SettingsInitialization } from '@/features/settings/lib/storage/settings-initialization'
import { searchSettingRecords } from '@/features/settings/lib/search/settings-search'
import { SettingsSearchIndexCache } from '@/features/settings/lib/search/settings-search-index-cache'
import type { SearchResult } from '@/features/settings/types/search/search-result'
import type { SearchState } from '@/features/settings/types/search/search-state'
import type { Settings } from '@/features/settings/types/state/settings'

export type { Settings } from '@/features/settings/types/state/settings'

interface SettingsStoreState {
  settings: Settings
  search: SearchState
}

type SettingsSet = (recipe: (state: SettingsStoreState) => void) => void

interface SettingsActions {
  updateSettingsFromJSON: (jsonString: string) => boolean
  initializeSettings: (loadedSettings: Settings) => void
  applyShellSettings: (values: Readonly<Record<string, unknown>>) => void
  resetToDefaults: () => Promise<void>
  updateSetting: <K extends keyof Settings>(key: K, value: Settings[K]) => Promise<void>
  setSearchQuery: (query: string) => void
  runSearch: () => void
  clearSearch: () => void
}

const searchIndexCache = new SettingsSearchIndexCache()
const initialization = new SettingsInitialization()

export function initializeSettingsStore(): Promise<Settings> {
  return initialization.run(() =>
    initializeSettingsState((loadedSettings) => {
      useSettingsStore.getState().initializeSettings(loadedSettings)
    }),
  )
}

function replaceSettings(set: SettingsSet, settings: Settings): void {
  set((state) => {
    state.settings = settings
  })
}

function patchSearch(set: SettingsSet, patch: Partial<SearchState>): void {
  set((state) => {
    Object.assign(state.search, patch)
  })
}

function applyImportedSettings(set: SettingsSet, jsonString: string): boolean {
  const validatedSettings = parseSettingsImportJson(jsonString)
  if (!validatedSettings) return false

  replaceSettings(set, validatedSettings)
  applySettingsSideEffects(validatedSettings)
  persistSettings(validatedSettings)
  return true
}

function importSettings(set: SettingsSet, jsonString: string): boolean {
  try {
    return applyImportedSettings(set, jsonString)
  } catch (error) {
    console.error('Error parsing settings JSON:', error)
    return false
  }
}

function applyShellSettings(set: SettingsSet, values: Readonly<Record<string, unknown>>): void {
  const next = resolveShellSettings(useSettingsStore.getState().settings, values)
  replaceSettings(set, next)
  applyTypographySettings(next)
}

function resetSettings(set: SettingsSet): void {
  const nextSettings = getDefaultSettingsSnapshot()
  replaceSettings(set, nextSettings)
  applySettingsSideEffects(nextSettings)
  persistSettings(nextSettings)
}

function updateOneSetting<K extends keyof Settings>(
  set: SettingsSet,
  key: K,
  value: Settings[K],
): void {
  const normalizedValue = normalizeSettingValue(key, value)
  if (writeSettingToShell(key, normalizedValue)) return

  set((state) => {
    state.settings[key] = normalizedValue
  })

  applySettingSideEffect(key, normalizedValue, () => useSettingsStore.getState().settings)
  persistSettingsDebounced({ [key]: normalizedValue })
}

function setSearchQuery(set: SettingsSet, query: string): void {
  patchSearch(set, { query })
  useSettingsStore.getState().runSearch()
}

function runSearch(set: SettingsSet): void {
  const query = useSettingsStore.getState().search.query.trim().toLowerCase()

  if (!query) {
    patchSearch(set, { results: [], isSearching: false })
    return
  }

  patchSearch(set, { isSearching: true })

  const records = searchIndexCache.peek()
  if (!records) {
    void searchIndexCache.load().then(() => useSettingsStore.getState().runSearch())
    return
  }

  patchSearch(set, { results: searchSettingRecords(records, query), isSearching: false })
}

function createSettingsActions(set: SettingsSet): SettingsActions {
  return {
    updateSettingsFromJSON: (jsonString) => importSettings(set, jsonString),
    initializeSettings: (loadedSettings) => replaceSettings(set, loadedSettings),
    applyShellSettings: (values) => applyShellSettings(set, values),
    resetToDefaults: async () => resetSettings(set),
    updateSetting: async (key, value) => updateOneSetting(set, key, value),
    setSearchQuery: (query) => setSearchQuery(set, query),
    runSearch: () => runSearch(set),
    clearSearch: () => patchSearch(set, { query: '', results: [], isSearching: false }),
  }
}

export const useSettingsStore = create(
  immer(
    combine(
      {
        settings: getDefaultSettingsSnapshot(),
        search: {
          query: '',
          results: [] as SearchResult[],
          isSearching: false,
        } as SearchState,
      },
      (set): SettingsActions => createSettingsActions(set),
    ),
  ),
)

export { getDefaultSetting }
