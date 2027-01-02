import { declaredDraft } from '@/components/layout/action/home-actions'
import { declaredDialog } from '@/features/extension-page/dialog/dialog-request'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'
import { report } from '@/lib/errors/report'
import { treeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import type { DraftTarget } from '@/entries/document/draft-target'
import { killAgent } from '@/features/agent/lib/chat/kill-agent'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import {
  cancelMove,
  createFolder,
  newThread,
  removeRow,
  renameRow,
} from '@/features/window/row-commands/core-row-commands'
import {
  actionFailure,
  runExtensionRowAction,
} from '@/features/window/row-commands/extension-row-command'
import { moveRow } from '@/features/window/row-commands/row-move'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import { CORE_ROW_ACTION, extensionRowActions } from '@/features/window/space-rows/row-menu'
import type { SpaceRows } from '@/features/window/space-rows/space-rows'

const MOVE = 'moveRow'

type MoveIntent = Extract<NativeChromeIntent, { type: typeof MOVE }>
type RowIntent = Extract<NativeChromeIntent, { type: 'rowAction' }> | MoveIntent

interface RowContext extends SpaceRows {
  space: Pick<HostedSpace, 'id' | 'hostId'>
  menus: NativeSidebar['actions']
  contributions: readonly ExtensionContribution[]
  running: ReadonlyMap<string, ActiveSession>
  openDraft: (target: DraftTarget) => void
  closeList: () => void
}

export function treeLocks({ rows, facts }: SpaceRows) {
  const where = (test: (row: SidebarRow, held: RowFacts) => boolean) =>
    new Set(
      rows.flatMap((row) => {
        const held = facts.get(row.id)
        return held && test(row, held) ? [row.id] : []
      }),
    )
  return {
    busy: where((_, held) => !held.ready),
    off: where((_, held) => held.ownerOff),
    frozen: where((row, held) => held.ownerOff && (row.kind === 'folder' || held.owner !== null)),
    threadless: where((_, held) => held.folder !== undefined && !held.thread),
    folderless: where((_, held) => held.thread !== undefined && !held.folder),
  }
}

function drafted(context: RowContext, target: DraftTarget): void {
  context.closeList()
  context.openDraft(target)
}

type RowAction = ReturnType<typeof extensionRowActions>[number]

interface Picked {
  action: RowAction
  row: SidebarRow
  folderId?: string
  threadId?: string
}

function draftFrom(context: RowContext, { action, row, folderId }: Picked): void {
  const at = { spaceId: context.space.id, folderId: folderId ?? '', parentThreadId: '' }
  const mode = action.opens?.newThread?.mode
  const draft = declaredDraft(at, mode, actionFailure(action, row.label))
  if (draft) drafted(context, draft)
}

function dialogFrom(context: RowContext, picked: Picked): boolean {
  const { action, row, folderId, threadId } = picked
  if (!action.opens) return false
  const { space, contributions } = context
  const failed = actionFailure(action, row.label)
  const target = { hostId: space.hostId, spaceId: space.id, threadId, failed }
  const extension = contributions.find((held) => held.id === action.extensionId)
  try {
    const at = {
      ...target,
      row: { rowId: row.id, folderId },
      working: row.working,
      holds: action.hold,
    }
    const dialog = declaredDialog(extension, action.opens, at)
    const opened = useExtensionDialogStore.getState().open(dialog)
    context.closeList()
    return opened
  } catch (err) {
    report(err, { action: failed })
    return true
  }
}

function runExtension(context: RowContext, row: SidebarRow, facts: RowFacts, actionId: string) {
  const action = extensionRowActions(row, facts, context.contributions).find(
    (held) => held.id === actionId,
  )
  if (!action) return
  const folderId = row.kind === 'folder' || facts.owner !== null ? facts.folder?.id : undefined
  const threadId = row.kind === 'chat' ? row.id : undefined
  const picked = { action, row, folderId, threadId }
  if (action.opens?.newThread) return draftFrom(context, picked)
  if (action.opens?.modal && !action.opens.when) return void dialogFrom(context, picked)
  const target = { space: context.space, rowId: row.id, label: row.label, folderId, threadId }
  const reopen = () => dialogFrom(context, picked)
  void runExtensionRowAction(action, { ...target, reopen })
}

function offeredRow(context: RowContext, rowId: string, actionId: string) {
  const row = context.rows.find((held) => held.id === rowId)
  const facts = context.facts.get(rowId)
  if (!row || !facts) return null
  const offered = context.menus[rowId]?.some((held) => held.id === actionId && held.enabled)
  return offered ? { row, facts } : null
}

function runMenuAction(context: RowContext, rowId: string, actionId: string): void {
  const offered = offeredRow(context, rowId, actionId)
  if (!offered) return
  const { row, facts } = offered
  const { space } = context
  switch (actionId) {
    case CORE_ROW_ACTION.newThread:
      return newThread(space, row, facts, (target) => drafted(context, target))
    case CORE_ROW_ACTION.rename:
      return void renameRow(space, row, facts)
    case CORE_ROW_ACTION.newFolder:
      return void createFolder(space, row, facts)
    case CORE_ROW_ACTION.cancelMove:
      return void cancelMove(space, row.id)
    case CORE_ROW_ACTION.killAgent: {
      const session = context.running.get(rowId)
      return void (session && killAgent(session))
    }
    case CORE_ROW_ACTION.remove:
      return void removeRow(space, row, facts)
    default:
      return runExtension(context, row, facts, actionId)
  }
}

function drop(context: RowContext, { rowId, targetId, position }: MoveIntent): void {
  const { rows, space } = context
  const offered = treeDropTargets(rows, rowId, treeLocks(context))?.targets[targetId]
  if (!offered?.modes[position]) return
  void moveRow(space, context, { subjectId: rowId, targetId, mode: position })
}

export function runRowIntent(context: RowContext, intent: RowIntent): void {
  if (intent.type === MOVE) return drop(context, intent)
  runMenuAction(context, intent.rowId, intent.actionId)
}
