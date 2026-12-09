export interface DiscardRisk {
  label: string
  branch: string
  defaultBranch: boolean
  uncommittedFiles: number
  unmergedCommits: number
}
