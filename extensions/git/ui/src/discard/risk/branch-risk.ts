import { isRiskCounts, type RiskCounts } from './risk-counts'

export interface BranchRisk {
  branch: string
  risk: RiskCounts
}

export function isBranchRisk(value: unknown): value is BranchRisk {
  if (typeof value !== 'object' || value === null) return false
  const held = value as Record<string, unknown>
  return typeof held.branch === 'string' && isRiskCounts(held.risk)
}
