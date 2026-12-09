export const CASCADE_LEAD = [
  'All workspaces in this repository will be deleted.',
  'Every worktree Crowbar created for them is removed from disk.',
] as const

export const RISK_LEAD = [
  'This work exists nowhere else — not on another branch, a remote or a tag.',
  'Deleting removes it for good. Your own checkout is never touched.',
] as const

export const CANCEL_LABEL = 'Cancel'
export const CONFIRM_LABEL = 'Delete repository'
export const RISK_CONFIRM_LABEL = 'Delete anyway'
export const FAILED_LABEL = 'Could not read the work at risk'

export function confirmTitle(label: string): string {
  return `Delete repository “${label}”?`
}

export function riskTitle(label: string): string {
  return `Delete repository “${label}” and lose work?`
}
