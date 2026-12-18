import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DraftTarget {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: 'new' | 'import'
}

const IMPORT = 'import'

export const NO_DRAFT: DraftTarget = { spaceId: '', folderId: '', parentThreadId: '', mode: 'new' }

export function draftOf(params: PaneParams): DraftTarget {
  return {
    spaceId: params.spaceId ?? '',
    folderId: params.folderId ?? '',
    parentThreadId: params.parentThreadId ?? '',
    mode: params.mode === IMPORT ? IMPORT : 'new',
  }
}
