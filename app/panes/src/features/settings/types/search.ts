import type { SettingsTab } from '@/features/window/stores/settings-tab'
export interface SettingSearchRecord {
  id: string
  tab: SettingsTab
  section: string
  label: string
  description: string
  keywords?: string[]
}

export interface SearchResult extends SettingSearchRecord {
  score: number
}

export interface SearchState {
  query: string
  results: SearchResult[]
  isSearching: boolean
}
