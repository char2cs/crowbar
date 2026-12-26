export interface RiskCounts {
  uncommittedFiles: number
  unmergedCommits: number
}

export function isRiskCounts(value: unknown): value is RiskCounts {
  if (typeof value !== 'object' || value === null) return false
  const counts = value as Record<string, unknown>
  return typeof counts.uncommittedFiles === 'number' && typeof counts.unmergedCommits === 'number'
}
