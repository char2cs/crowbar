import { patchEntities } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { runAction } from '@/lib/api/extension/run-action'
import { report } from '@/lib/errors/report'
import { holdRowRemoval } from '@/lib/store/local-operations'
import { retryFolder, type SpaceRef } from '@/features/window/row-commands/tree-calls'
import type { ResolvedAction } from '@/features/window/space-rows/extension-row-actions'

export interface ActionRow extends SpaceRef {
  rowId: string
  label: string
  folderId?: string
  threadId?: string
}

const KEEP = 'keep-work-at-risk'

const toastTitle = (action: ResolvedAction, row: ActionRow) =>
  `Couldn’t ${action.label.replace(/…|\.\.\./g, '')} ${row.label}`

function callOf(action: ResolvedAction, { spaceId, folderId, threadId }: ActionRow) {
  const target = { spaceId, folderId, threadId }
  return { extensionId: action.extensionId, action: action.id, origin: 'user' as const, ...target }
}

async function retry(action: ResolvedAction, row: ActionRow, folderId: string): Promise<void> {
  const key = entityKey(row.hostId, folderId)
  const undo = patchEntities('folder', { [key]: { state: { kind: 'busy' } } })
  try {
    await retryFolder(row, folderId)
  } catch (err) {
    undo()
    report(err, { action: toastTitle(action, row) })
  }
}

async function held(action: ResolvedAction, row: ActionRow): Promise<void> {
  const { rowId, spaceId, folderId } = row
  const threadId = rowId === folderId ? undefined : rowId
  const removal = holdRowRemoval({ kind: 'row.hold', spaceId, folderId, threadId })
  try {
    await runAction({
      ...callOf(action, row),
      operationId: crypto.randomUUID(),
      consent: KEEP,
      resumeConsent: KEEP,
    })
    removal.settle()
  } catch (err) {
    removal.restore()
    report(err, { action: toastTitle(action, row) })
  }
}

export async function runExtensionRowAction(
  action: ResolvedAction,
  row: ActionRow,
): Promise<void> {
  if (action.retry && row.folderId) return retry(action, row, row.folderId)
  if (action.hold) return held(action, row)
  try {
    await runAction(callOf(action, row))
  } catch (err) {
    report(err, { action: toastTitle(action, row) })
  }
}
