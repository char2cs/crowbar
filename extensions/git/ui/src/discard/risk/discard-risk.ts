export interface DiscardRisk {
  label: string
  branch: string
  defaultBranch: boolean
  uncommittedFiles: number
  unmergedCommits: number
}

export function isDiscardRisk(value: unknown): value is DiscardRisk {
  if (typeof value !== 'object' || value === null) return false
  const risk = value as Record<string, unknown>
  return (
    typeof risk.label === 'string' &&
    typeof risk.branch === 'string' &&
    typeof risk.defaultBranch === 'boolean' &&
    typeof risk.uncommittedFiles === 'number' &&
    typeof risk.unmergedCommits === 'number'
  )
}
