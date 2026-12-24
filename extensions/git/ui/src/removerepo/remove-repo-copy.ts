export const CASCADE_LEAD = [
  'All workspaces in this repository will be deleted.',
  'Every worktree Crowbar created for them is removed from disk.',
] as const

export const DELETE_LABEL = 'Delete repository'

export function removeTitle(label: string): string {
  return `Delete repository “${label}”?`
}

export function removeAtRiskTitle(label: string): string {
  return `Delete repository “${label}” and lose work?`
}

export function threadsLine(count: number): string {
  if (count === 1) return '1 thread is deleted with this repository.'
  return `${count} threads are deleted with this repository.`
}
