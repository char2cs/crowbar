import { getReviewFiles } from '../api/review-api'
import { reviewFilesSummaryToChangedFiles } from '../lib/review-file-summary-to-git-diff'
import type { DiffScope } from '../types/diff-scope'
import type { GitDiff } from '../types/git-diff'
import type { UseReviewFilesSummaryResult } from '../types/use-review-files-summary-result'
import { useScopedRead } from './use-scoped-read'

const EMPTY_FILES: GitDiff[] = []

async function readChangedFiles(scope: DiffScope): Promise<GitDiff[]> {
  return reviewFilesSummaryToChangedFiles(await getReviewFiles(scope))
}

export function useReviewFilesSummary(
  wsId: string | null,
  commit?: string,
): UseReviewFilesSummaryResult {
  const { value, loaded, failed } = useScopedRead(wsId, commit, readChangedFiles, EMPTY_FILES)
  return { files: value, loaded, failed }
}
