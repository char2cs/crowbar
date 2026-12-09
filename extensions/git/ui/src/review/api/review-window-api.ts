import { callGit, GIT_ACTION } from './git-call'

export const DIFF_VIEW = {
  files: 'files',
  outline: 'outline',
  patch: 'patch',
  sides: 'sides',
} as const

type DiffView = (typeof DIFF_VIEW)[keyof typeof DIFF_VIEW]

export interface DiffScope {
  wsId: string
  commit?: string
}

function scopeArgs(scope: DiffScope): { workspace: string; commit?: string } {
  if (!scope.commit) return { workspace: scope.wsId }
  return { workspace: scope.wsId, commit: scope.commit }
}

export function diffArgs(scope: DiffScope, view: DiffView, extra: object = {}): object {
  return { ...scopeArgs(scope), view, ...extra }
}

export interface HunkShape {
  oldStart: number
  oldLines: number
  newStart: number
  newLines: number
}

export interface FileOutline {
  path: string
  oldPath?: string
  hunks: HunkShape[]
  isPartial: boolean
  isBinary: boolean
}

interface WireFileOutline extends Omit<FileOutline, 'hunks'> {
  hunks: HunkShape[] | null
}

export async function getReviewOutline(scope: DiffScope): Promise<FileOutline[]> {
  const raw = await callGit<WireFileOutline[] | null>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.outline),
  )
  return (raw ?? []).map((f) => ({ ...f, hunks: f.hunks ?? [] }))
}

export interface ReviewPatch {
  patch: string
  truncated: boolean
}

interface WirePatch {
  text: string
  lines: number
  truncated: boolean
}

export async function getReviewPatch(
  scope: DiffScope,
  path: string,
  maxLines?: number,
): Promise<ReviewPatch> {
  const limit = maxLines === undefined ? {} : { maxLines }
  const raw = await callGit<WirePatch>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.patch, { path, ...limit }),
  )
  return { patch: raw.text, truncated: raw.truncated }
}

interface ReviewFileSides {
  old: string | null
  new: string | null
}

export async function getReviewFileSides(
  scope: DiffScope,
  path: string,
  oldPath?: string,
): Promise<ReviewFileSides> {
  const renamed = oldPath !== undefined && oldPath !== path ? { oldPath } : {}
  return callGit<ReviewFileSides>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.sides, { path, ...renamed }),
  )
}

export interface SearchHit {
  path: string
  side: 'old' | 'new'
  lineNumber: number
  preview: string
}

export interface SearchDiffOptions {
  regex?: boolean
  caseSensitive?: boolean
  limit?: number
}

export interface SearchDiffResult {
  hits: SearchHit[]
  truncated: boolean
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

function definedOptions(opts: SearchDiffOptions = {}): SearchDiffOptions {
  return Object.fromEntries(
    Object.entries(opts).filter(([, value]) => value !== undefined && value !== false),
  )
}
