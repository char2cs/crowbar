import { callGit, GIT_ACTION } from '@/review/gitcall/git-call'
import { DIFF_VIEW, diffArgs } from './diff-args'
import type { DiffScope } from './diff-scope'
import type { FilePage } from './file-page'
import type { FilePosition } from './file-position'
import type { ListedFile } from './listed-file'

export function getFilePage(scope: DiffScope, from: FilePosition | null): Promise<FilePage> {
  const position = from === null ? {} : { from }
  return callGit<FilePage>(GIT_ACTION.diff, diffArgs(scope, DIFF_VIEW.files, position))
}

export async function getListedFile(
  scope: DiffScope,
  path: string,
): Promise<ListedFile | undefined> {
  const { files } = await callGit<FilePage>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.file, { path }),
  )
  return files.at(0)
}
