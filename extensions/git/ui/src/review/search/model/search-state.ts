import type { SearchDiffResult } from './search-diff-result'

export interface SearchState {
  result: SearchDiffResult
  error: string | null
  searching: boolean
  activeIndex: number
}
