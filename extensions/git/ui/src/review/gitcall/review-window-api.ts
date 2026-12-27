import type { DiffScope } from '@/review/file/diff-scope'
import type { FileOutline } from '@/review/file/file-outline'
import type { HunkShape } from '@/review/file/hunk-shape'
import type { ReviewPatch } from '@/review/window/review-patch'
import type { SearchDiffOptions } from '@/review/search/search-diff-options'
import type { SearchDiffResult } from '@/review/search/search-diff-result'
import type { SearchHit } from '@/review/search/search-hit'
import { callGit, GIT_ACTION } from './git-call'

export const DIFF_VIEW = {
  files: 'files',
  outline: 'outline',
  patch: 'patch',
  sides: 'sides',
  images: 'images',
} as const

type DiffView = (typeof DIFF_VIEW)[keyof typeof DIFF_VIEW]

interface WireFileOutline extends Omit<FileOutline, 'hunks'> {
  hunks: HunkShape[] | null
}

interface WirePatch {
  text: string
  lines: number
  truncated: boolean
  whole: boolean
  next: number
}

interface PatchRequest {
  path: string
  maxLines?: number
  oldPath?: string
}

interface ReviewFileSides {
  old: string | null
  new: string | null
}

function scopeArgs(scope: DiffScope): { workspace: string; commit?: string } {
  if (!scope.commit) return { workspace: scope.wsId }
  return { workspace: scope.wsId, commit: scope.commit }
}

export function diffArgs(scope: DiffScope, view: DiffView, extra: object = {}): object {
  return { ...scopeArgs(scope), view, ...extra }
}

export async function getReviewOutline(scope: DiffScope): Promise<FileOutline[]> {
  const raw = await callGit<WireFileOutline[] | null>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.outline),
  )
  return (raw ?? []).map((file) => ({ ...file, hunks: file.hunks ?? [] }))
}

async function readPatch(
  scope: DiffScope,
  request: PatchRequest,
  position: { offset?: number } = {},
): Promise<WirePatch> {
  const args = diffArgs(scope, DIFF_VIEW.patch, { ...request, ...position })
  const piece = await callGit<WirePatch>(GIT_ACTION.diff, args)
  if (request.maxLines || !piece.next) return piece
  const rest = await readPatch(scope, request, { offset: piece.next })
  return { ...rest, text: `${piece.text}${rest.text}`, whole: false }
}

export async function getReviewPatch(
  scope: DiffScope,
  path: string,
  maxLines?: number,
  oldPath?: string,
): Promise<ReviewPatch> {
  const limit = maxLines === undefined ? {} : { maxLines }
  const raw = await readPatch(scope, { path, ...limit, ...renameArgs(path, oldPath) })
  return { patch: raw.text, truncated: raw.truncated, whole: raw.whole }
}

interface ReviewImages {
  old_blob_base64: string | null
  new_blob_base64: string | null
  too_large: boolean
}

type ImageSide = 'old' | 'new'

interface WireImageChunk {
  data: string | null
  next: number
  too_large: boolean
}

interface ImageContent {
  data: string | null
  tooLarge: boolean
}

function renameArgs(path: string, oldPath?: string): { oldPath?: string } {
  return oldPath !== undefined && oldPath !== path ? { oldPath } : {}
}

async function readImageSide(
  scope: DiffScope,
  image: { path: string; oldPath?: string; side: ImageSide },
  offset = 0,
): Promise<ImageContent> {
  const { path, oldPath, side } = image
  const extra = { path, side, offset, ...renameArgs(path, oldPath) }
  const chunk = await callGit<WireImageChunk>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.images, extra),
  )
  if (!chunk.next) return { data: chunk.data, tooLarge: chunk.too_large }
  const rest = await readImageSide(scope, image, chunk.next)
  if (rest.data === null) return rest
  return { data: `${chunk.data}${rest.data}`, tooLarge: rest.tooLarge }
}

export async function getReviewImages(
  scope: DiffScope,
  path: string,
  oldPath?: string,
): Promise<ReviewImages> {
  const [old, next] = await Promise.all([
    readImageSide(scope, { path, oldPath, side: 'old' }),
    readImageSide(scope, { path, oldPath, side: 'new' }),
  ])
  return {
    old_blob_base64: old.data,
    new_blob_base64: next.data,
    too_large: old.tooLarge || next.tooLarge,
  }
}

export async function getReviewFileSides(
  scope: DiffScope,
  path: string,
  oldPath?: string,
): Promise<ReviewFileSides> {
  return callGit<ReviewFileSides>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.sides, { path, ...renameArgs(path, oldPath) }),
  )
}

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
