import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DraftTarget {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: 'new' | 'import'
}

const NEW = 'new'
const IMPORT = 'import'

export const NO_DRAFT: DraftTarget = { spaceId: '', folderId: '', parentThreadId: '', mode: NEW }

export function paramsOf(target: DraftTarget): PaneParams {
  return Object.fromEntries(Object.entries(target).filter(([, value]) => value !== ''))
}

export function draftOf(params: PaneParams): DraftTarget {
  return {
    spaceId: params.spaceId ?? '',
    folderId: params.folderId ?? '',
    parentThreadId: params.parentThreadId ?? '',
    mode: params.mode === IMPORT ? IMPORT : NEW,
  }
}
