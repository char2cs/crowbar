import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DraftTarget {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: 'new' | 'import'
}

const IMPORT = 'import'

export function draftModeOf(mode: string | undefined): DraftTarget['mode'] | null {
  return mode === 'new' || mode === IMPORT ? mode : null
}

export const NO_DRAFT: DraftTarget = { spaceId: '', folderId: '', parentThreadId: '', mode: 'new' }

export function draftOf(params: PaneParams): DraftTarget {
  return {
    spaceId: params.spaceId ?? '',
    folderId: params.folderId ?? '',
    parentThreadId: params.parentThreadId ?? '',
    mode: draftModeOf(params.mode) ?? 'new',
  }
}
