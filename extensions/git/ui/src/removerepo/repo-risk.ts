export interface RepoRisk {
  label: string
  uncommittedFiles: number
  unmergedCommits: number
}

export function isRepoRisk(value: unknown): value is RepoRisk {
  if (typeof value !== 'object' || value === null) return false
  const risk = value as Record<string, unknown>
  return (
    typeof risk.label === 'string' &&
    typeof risk.uncommittedFiles === 'number' &&
    typeof risk.unmergedCommits === 'number'
  )
}
