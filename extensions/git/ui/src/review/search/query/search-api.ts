import { scopeArgs } from '@/listing/diff-args'
import type { DiffScope } from '@/listing/diff-scope'
import type { SearchDiffOptions } from '@/review/search/search-diff-options'
import type { SearchDiffResult } from '@/review/search/search-diff-result'
import type { SearchHit } from '@/review/search/search-hit'
import { callGit, GIT_ACTION } from '@/review/gitcall/git-call'

function definedOptions(opts: SearchDiffOptions = {}): SearchDiffOptions {
  return Object.fromEntries(
    Object.entries(opts).filter(([, value]) => value !== undefined && value !== false),
  )
}

export async function searchReviewDiff(
  scope: DiffScope,
  query: string,
  opts?: SearchDiffOptions,
): Promise<SearchDiffResult> {
  const raw = await callGit<{ hits: SearchHit[] | null; truncated: boolean }>(
    GIT_ACTION.reviewSearch,
    { ...scopeArgs(scope), query, ...definedOptions(opts) },
  )
  return { hits: raw.hits ?? [], truncated: raw.truncated ?? false }
}
