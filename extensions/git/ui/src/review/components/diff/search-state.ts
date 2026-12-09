import type { SearchDiffResult } from '../../types/search-diff-result'

export interface SearchState {
  result: SearchDiffResult
  error: string | null
  searching: boolean
  activeIndex: number
}
