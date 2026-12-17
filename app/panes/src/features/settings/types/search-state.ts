import type { SearchResult } from '@/features/settings/types/search-result'

export interface SearchState {
  query: string
  results: SearchResult[]
  isSearching: boolean
}
