import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import type { PaneParams } from '@/sdk/pane/pane-params'

export interface DialogRequest {
  id: string
  hostId: string
  spaceId: string
  extensionId: string
  extensionName: string
  modal: Pick<ExtensionContribution['modals'][number], 'id' | 'title' | 'entry' | 'size'>
  params: PaneParams
  row: { rowId: string; folderId?: string }
  onClose: string | null
  holds: boolean
  failed: string
}

interface Asked {
  modal: string
  onClose: string
}

type Target = Pick<DialogRequest, 'hostId' | 'spaceId' | 'row' | 'holds' | 'failed'> & {
  threadId?: string
  working: boolean
}

function paramOf(name: string, target: Target): string | undefined {
  const { spaceId, row, threadId, working } = target
  if (name === 'folder') return row.folderId
  if (name === 'thread') return threadId
  if (name === 'space') return spaceId
  if (name === 'working') return working ? 'true' : undefined
  throw new UserFacingError(`the modal parameter "${name}" is not known`)
}

export function declaredDialog(
  extension: ExtensionContribution | undefined,
  { modal, onClose }: Asked,
  target: Target,
): DialogRequest {
  const declared = extension?.modals.find((held) => held.id === modal)
  if (!extension || !declared) throw new UserFacingError(`the modal "${modal}" is not declared`)
  const params = declared.params.flatMap((name) => {
    const value = paramOf(name, target)
    return value ? [[name, value] as const] : []
  })
  const { hostId, spaceId, row, holds, failed } = target
  return {
    id: crypto.randomUUID(),
    hostId,
    spaceId,
    extensionId: extension.id,
    extensionName: extension.name || extension.id,
    modal: declared,
    params: Object.fromEntries(params),
    row,
    onClose: onClose || null,
    holds,
    failed,
  }
}
