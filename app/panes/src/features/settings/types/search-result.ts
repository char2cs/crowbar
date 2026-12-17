import type { SettingSearchRecord } from '@/features/settings/types/setting-search-record'

export interface SearchResult extends SettingSearchRecord {
  score: number
}
