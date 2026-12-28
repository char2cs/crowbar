import { DIFF_VIEW, diffArgs } from '@/listing/diff-args'
import type { DiffScope } from '@/listing/diff-scope'
import { nameArgs, type DiffTarget } from '@/review/gitcall/diff-target'
import { callGit, GIT_ACTION } from '@/review/gitcall/git-call'
import type { ChangedImages } from './changed-images'

interface ImageChunk {
  data: string | null
  next: number
  too_large: boolean
}

interface ImageSide {
  data: string | null
  tooLarge: boolean
}

async function readSide(scope: DiffScope, image: object, offset = 0): Promise<ImageSide> {
  const args = diffArgs(scope, DIFF_VIEW.images, { ...image, offset })
  const chunk = await callGit<ImageChunk>(GIT_ACTION.diff, args)
  if (!chunk.next) return { data: chunk.data, tooLarge: chunk.too_large }
  const rest = await readSide(scope, image, chunk.next)
  return rest.data === null ? rest : { ...rest, data: `${chunk.data}${rest.data}` }
}

export async function getImages(scope: DiffScope, target: DiffTarget): Promise<ChangedImages> {
  const names = nameArgs(target)
  const [before, after] = await Promise.all([
    readSide(scope, { ...names, side: 'old' }),
    readSide(scope, { ...names, side: 'new' }),
  ])
  return { old: before.data, new: after.data, tooLarge: before.tooLarge || after.tooLarge }
}
