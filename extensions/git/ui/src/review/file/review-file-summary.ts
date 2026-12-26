export interface ReviewFileSummary {
  path: string
  old_path?: string
  status: 'added' | 'modified' | 'deleted' | 'renamed' | 'untracked'
  additions: number
  deletions: number
  uncommitted: boolean
  staged: boolean
}
