import { patchEntities } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { runAction } from '@/lib/api/extension/run-action'
import { problemOf } from '@/lib/errors/problem/problem'
import { report } from '@/lib/errors/report'
import type { DialogRequest } from '@/features/extension-page/dialog/dialog-store'
import type { ModalResult } from '@/sdk/dialog/modal-result'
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
  reopen?: () => void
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

type Call = Parameters<typeof runAction>[0]

async function removing(
  { rowId, space, folderId }: Omit<ActionRow, 'label' | 'threadId'>,
  call: Call,
  refused: (err: unknown) => void,
): Promise<void> {
  const threadId = rowId === folderId ? undefined : rowId
  const removal = holdRowRemoval({ kind: 'row.hold', spaceId: space.id, folderId, threadId })
  try {
    await runAction({ ...call, operationId: crypto.randomUUID() })
    removal.settle()
  } catch (err) {
    removal.restore()
    refused(err)
  }
}

function asksInDialog({ extensionId, opens }: ResolvedAction, err: unknown): boolean {
  if (!opens?.when) return false
  const reason = problemOf(err).message.split(`of ${extensionId}: `).at(-1)
  return Boolean(reason?.startsWith(opens.when))
}

function held(action: ResolvedAction, row: ActionRow): Promise<void> {
  const call = { ...callOf(action, row), consent: KEEP, resumeConsent: KEEP }
  return removing(row, call, (err) => {
    if (row.reopen && asksInDialog(action, err)) return row.reopen()
    report(err, { action: actionFailure(action, row.label) })
  })
}

export function closeRowDialog(dialog: DialogRequest, result: ModalResult | undefined): void {
  const { onClose, spaceId, hostId, extensionId, failed } = dialog
  if (!result || !onClose) return
  const consent = result.consent ?? KEEP
  const call: Call = {
    extensionId,
    action: onClose,
    origin: 'user',
    spaceId,
    folderId: dialog.row.folderId,
    threadId: dialog.row.rowId === dialog.row.folderId ? undefined : dialog.row.rowId,
    values: result.value ?? undefined,
    consent,
    resumeConsent: result['resume-consent'] ?? consent,
  }
  const space = { id: spaceId, hostId }
  void removing({ ...dialog.row, space }, call, (err) => report(err, { action: failed }))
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
