export const MOVE_LEAD = 'The thread gets a new branch with its own worktree.'
export const NAME_LABEL = 'Branch name'
export const NAME_HINT = 'Empty picks a name for you'
export const REPOSITORY_LABEL = 'Repository'
export const REPOSITORY_HINT = 'Choose a repository'
export const NO_REPOSITORY = 'This space has no repository yet.'
export const WAITS_FOR_TURN = 'The thread moves when its turn ends.'
export const MOVE_LABEL = 'Move'
export const OPTIONS_FAILED = 'Could not read the repository.'
export const CHECK_FAILED = 'Could not check the name. Try again.'

export function changedFilesLine(files: number): string {
  if (files === 1) return '1 uncommitted file stays where it is.'
  return `${files} uncommitted files stay where they are.`
}
