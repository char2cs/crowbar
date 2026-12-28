import { DIFF_VIEW, diffArgs } from '@/listing/diff-args'
import type { DiffScope } from '@/listing/diff-scope'
import { callGit, GIT_ACTION } from './git-call'
import { nameArgs, type DiffTarget } from './diff-target'

interface PatchText {
  text: string
  whole: boolean
  next: number
}

interface PatchSpan {
  offset?: number
  maxLines?: number
}

interface ExcerptPlace {
  side: 'old' | 'new'
  startLine: number
  line: number
}

interface FileSides {
  old: string | null
  new: string | null
}

export function getPatch(
  scope: DiffScope,
  target: DiffTarget,
  span: PatchSpan,
): Promise<PatchText> {
  const args = diffArgs(scope, DIFF_VIEW.patch, { ...nameArgs(target), ...span })
  return callGit<PatchText>(GIT_ACTION.diff, args)
}

export function getFileSides(scope: DiffScope, target: DiffTarget): Promise<FileSides> {
  return callGit<FileSides>(GIT_ACTION.diff, diffArgs(scope, DIFF_VIEW.sides, nameArgs(target)))
}

export async function getExcerpt(
  scope: DiffScope,
  path: string,
  place: ExcerptPlace,
): Promise<string> {
  const args = diffArgs(scope, DIFF_VIEW.excerpt, { path, ...place })
  const { text } = await callGit<{ text: string }>(GIT_ACTION.diff, args)
  return text
}
