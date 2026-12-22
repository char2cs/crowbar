import { getReviewFiles } from '@/review/gitcall/review-api'
import { reviewFilesSummaryToChangedFiles } from './review-file-summary-to-git-diff'
import type { DiffScope } from '@/review/file/diff-scope'
import type { GitDiff } from '@/review/file/git-diff'
import type { UseReviewFilesSummaryResult } from './use-review-files-summary-result'
import { useScopedRead } from '@/review/read/use-scoped-read'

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
