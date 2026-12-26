import { callGit, GIT_ACTION } from './git-call'
import type { GitCommit } from './git-commit'

const DEFAULT_LOG_LIMIT = 50

export async function getGitLog(
  wsId: string,
  limit = DEFAULT_LOG_LIMIT,
  skip = 0,
): Promise<GitCommit[]> {
  try {
    return await callGit<GitCommit[]>(GIT_ACTION.log, { workspace: wsId, limit, skip })
  } catch {
    return []
  }
}
