import { isBranchRisk, type BranchRisk } from '@/discard/risk/branch-risk'
import { isRiskCounts, type RiskCounts } from '@/discard/risk/risk-counts'

export interface RepoRisk extends RiskCounts {
  branches: BranchRisk[]
  threads: number
}

export function isRepoRisk(value: unknown): value is RepoRisk {
  if (!isRiskCounts(value)) return false
  const { branches, threads } = value as RiskCounts & Record<string, unknown>
  if (typeof threads !== 'number') return false
  return Array.isArray(branches) && branches.every(isBranchRisk)
}
