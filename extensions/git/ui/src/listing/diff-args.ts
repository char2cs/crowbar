import type { DiffScope } from './diff-scope'

export const DIFF_VIEW = {
  files: 'files',
  file: 'file',
  patch: 'patch',
  excerpt: 'excerpt',
  sides: 'sides',
  images: 'images',
} as const

type DiffView = (typeof DIFF_VIEW)[keyof typeof DIFF_VIEW]

export function scopeArgs({ wsId, commit, uncommitted }: DiffScope): object {
  return { workspace: wsId, ...(commit && { commit }), ...(uncommitted && { uncommitted }) }
}

export function diffArgs(scope: DiffScope, view: DiffView, extra: object = {}): object {
  return { ...scopeArgs(scope), view, ...extra }
}
