import type { SettingSearchRecord } from '@/features/settings/types/search/setting-search-record'

export interface SearchResult extends SettingSearchRecord {
  score: number
}
