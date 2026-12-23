import { patchEntities } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { runAction } from '@/lib/api/extension/run-action'
import { report } from '@/lib/errors/report'
import { holdRowRemoval } from '@/lib/store/local-operations'
import { retryFolder } from '@/features/window/row-commands/tree-calls'
import type { rowActions } from '@/features/window/space-rows/extension-row-actions'
import type { HostedSpace } from '@/core/entities/hosted-space'

type ResolvedAction = ReturnType<typeof rowActions>[number]

interface ActionRow {
  space: Pick<HostedSpace, 'id' | 'hostId'>
  rowId: string
  label: string
  folderId?: string
  threadId?: string
}

const KEEP = 'keep-work-at-risk'

export const actionFailure = (action: ResolvedAction, label: string) =>
  `Couldn’t ${action.label.replace(/…|\.\.\./g, '')} ${label}`

function callOf(action: ResolvedAction, { space, folderId, threadId }: ActionRow) {
  const target = { spaceId: space.id, folderId, threadId }
  return { extensionId: action.extensionId, action: action.id, origin: 'user' as const, ...target }
}

async function retry(action: ResolvedAction, row: ActionRow, folderId: string): Promise<void> {
  const key = entityKey(row.space.hostId, folderId)
  const undo = patchEntities('folder', { [key]: { state: { kind: 'busy' } } })
  try {
    await retryFolder(row.space, folderId)
  } catch (err) {
    undo()
    report(err, { action: actionFailure(action, row.label) })
  }
}

async function held(action: ResolvedAction, row: ActionRow): Promise<void> {
  const { rowId, space, folderId } = row
  const threadId = rowId === folderId ? undefined : rowId
  const removal = holdRowRemoval({ kind: 'row.hold', spaceId: space.id, folderId, threadId })
  const consents = { consent: KEEP, resumeConsent: KEEP }
  const call = { ...callOf(action, row), ...consents, operationId: crypto.randomUUID() }
  try {
    await runAction(call)
    removal.settle()
  } catch (err) {
    removal.restore()
    report(err, { action: actionFailure(action, row.label) })
  }
}

export async function runExtensionRowAction(action: ResolvedAction, row: ActionRow): Promise<void> {
  if (action.retry && row.folderId) return retry(action, row, row.folderId)
  if (action.hold) return held(action, row)
  try {
    await runAction(callOf(action, row))
  } catch (err) {
    report(err, { action: actionFailure(action, row.label) })
  }
}
