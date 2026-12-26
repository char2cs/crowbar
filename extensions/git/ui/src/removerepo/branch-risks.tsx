import { riskSummary } from '@/discard/discard-copy'
import type { BranchRisk } from '@/discard/risk/branch-risk'

interface BranchRisksProps {
  branches: BranchRisk[]
}

export function BranchRisks({ branches }: BranchRisksProps) {
  return (
    <ul>
      {branches.map(({ branch, risk }) => (
        <li key={branch}>
          <strong>{branch}</strong>
          <span>{riskSummary(risk)}</span>
        </li>
      ))}
    </ul>
  )
}
