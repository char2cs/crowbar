export interface RepositoryChoice {
  key: string
  label: string
}

export interface MoveOptions {
  inRepository: boolean
  repositories: RepositoryChoice[]
  changedFiles: number
}

export function isMoveOptions(value: unknown): value is MoveOptions {
  if (!isRecord(value)) return false
  const { inRepository, repositories, changedFiles } = value
  const typed = typeof inRepository === 'boolean' && typeof changedFiles === 'number'
  return typed && Array.isArray(repositories) && repositories.every(isChoice)
}

function isChoice(value: unknown): value is RepositoryChoice {
  return isRecord(value) && typeof value.key === 'string' && typeof value.label === 'string'
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}
