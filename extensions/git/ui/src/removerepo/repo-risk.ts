import { isBranchRisk, type BranchRisk } from '@/discard/risk/branch-risk'
import { isRiskCounts, type RiskCounts } from '@/discard/risk/risk-counts'

export interface RepoRisk extends RiskCounts {
  branches: BranchRisk[]
}

export function isRepoRisk(value: unknown): value is RepoRisk {
  if (!isRiskCounts(value)) return false
  const { branches } = value as RiskCounts & Record<string, unknown>
  return Array.isArray(branches) && branches.every(isBranchRisk)
}
