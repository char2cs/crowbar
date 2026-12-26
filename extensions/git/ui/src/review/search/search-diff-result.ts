import type { SearchHit } from './search-hit'

export interface SearchDiffResult {
  hits: SearchHit[]
  truncated: boolean
}
