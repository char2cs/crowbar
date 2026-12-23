import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DraftTarget {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: 'new' | 'import'
}

const NEW = 'new'
const IMPORT = 'import'

export function draftModeOf(mode: string | undefined): DraftTarget['mode'] | null {
  return mode === NEW || mode === IMPORT ? mode : null
}

export const NO_DRAFT: DraftTarget = { spaceId: '', folderId: '', parentThreadId: '', mode: NEW }

export function draftOf(params: PaneParams): DraftTarget {
  return {
    spaceId: params.spaceId ?? '',
    folderId: params.folderId ?? '',
    parentThreadId: params.parentThreadId ?? '',
    mode: draftModeOf(params.mode) ?? NEW,
  }
}
