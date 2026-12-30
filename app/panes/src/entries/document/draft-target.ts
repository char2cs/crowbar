import type { FlowName } from '@/sdk/host/flow-name'
import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DraftTarget {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: 'new' | 'import'
  flow?: FlowName
}

const NEW = 'new'
const IMPORT = 'import'

export function draftModeOf(mode: string | undefined): DraftTarget['mode'] | null {
  return mode === NEW || mode === IMPORT ? mode : null
}

export const NO_DRAFT: DraftTarget = { spaceId: '', folderId: '', parentThreadId: '', mode: NEW }

function flowOf({ flowExtension: ext, flow: id }: PaneParams): Pick<DraftTarget, 'flow'> {
  return ext && id ? { flow: { ext, id } } : {}
}

export function draftOf(params: PaneParams): DraftTarget {
  return {
    ...flowOf(params),
    spaceId: params.spaceId ?? '',
    folderId: params.folderId ?? '',
    parentThreadId: params.parentThreadId ?? '',
    mode: draftModeOf(params.mode) ?? NEW,
  }
}
