export const CASCADE_LEAD = [
  'All workspaces in this repository will be deleted.',
  'Every worktree Crowbar created for them is removed from disk.',
] as const

export const DELETE_LABEL = 'Delete repository'
export const NAME_FAILED_LABEL = 'Could not read the repository’s name'

export const REMOVE_TITLE = 'Delete repository?'
export const REMOVE_AT_RISK_TITLE = 'Delete repository and lose work?'

export function repoSubject(label: string): string {
  return `Repository “${label}”`
}

export function threadsLine(count: number): string {
  if (count === 1) return '1 thread is deleted with this repository.'
  return `${count} threads are deleted with this repository.`
}
