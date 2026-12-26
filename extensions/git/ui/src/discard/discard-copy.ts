import type { RiskCounts } from '@/discard/risk/risk-counts'

export const DISCARD_LEAD = [
  'This work exists nowhere else — not on another branch, a remote or a tag.',
  'Deleting removes it for good. Your own checkout is never touched.',
] as const

export const CANCEL_LABEL = 'Cancel'
export const CONFIRM_LABEL = 'Delete anyway'
export const FAILED_LABEL = 'Could not read the work at risk'

const SUMMARY_SEPARATOR = ' · '

export const DISCARD_TITLE = 'Delete workspace and lose work?'

export function discardSubject(label: string): string {
  return `Workspace “${label}”`
}

export function dropBranchLabel(branch: string): string {
  return `Also delete branch ${branch}`
}

export function riskSummary(risk: RiskCounts): string {
  return [
    counted(risk.uncommittedFiles, 'uncommitted file'),
    counted(risk.unmergedCommits, 'unmerged commit'),
  ]
    .filter((part) => part !== '')
    .join(SUMMARY_SEPARATOR)
}

function counted(count: number, noun: string): string {
  if (count === 0) return ''
  if (count === 1) return `${count} ${noun}`
  return `${count} ${noun}s`
}
