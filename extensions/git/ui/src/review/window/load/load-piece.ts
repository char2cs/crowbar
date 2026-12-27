import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import { getListedFile } from '@/listing/listing-api'
import { getPatch } from '@/review/gitcall/patch-api'
import type { ReviewPiece } from '@/review/piece/review-piece'

export const MOST_LINES = 10_000

const LINES_ONLY = 'diff --git a/f b/f\n--- a/f\n+++ b/f\n'

interface LoadedText {
  text: string
  whole: boolean
}

interface MeasuredFile {
  measured: ListedFile
}

interface LineSpan {
  from: number
  to?: number
}

async function readLines(
  scope: DiffScope,
  file: ListedFile,
  { from, to }: LineSpan,
): Promise<string> {
  const limit = to === undefined ? {} : { maxLines: to - from }
  const { text, next } = await getPatch(scope, file, { offset: from, ...limit })
  const done = next === 0 || next === to
  return done ? text : text + (await readLines(scope, file, { from: next, to }))
}

export async function loadPiece(
  scope: DiffScope,
  { file, part }: ReviewPiece,
): Promise<LoadedText | MeasuredFile> {
  if (part) {
    const text = await readLines(scope, file, { from: part.offset, to: part.offset + part.lines })
    return { text: part.offset === 0 ? text : LINES_ONLY + text, whole: false }
  }
  const { text, whole, next } = await getPatch(scope, file, { maxLines: MOST_LINES })
  if (next === 0) return { text, whole }
  const measured = await getListedFile(scope, file.path)
  if (measured?.parts) return { measured }
  return { text: text + (await readLines(scope, file, { from: next })), whole: false }
}
