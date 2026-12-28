export interface BranchStats {
  files: string
  lines?: { additions: number; deletions: number }
}
