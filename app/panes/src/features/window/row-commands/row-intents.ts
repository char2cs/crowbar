import { treeDropTargets, type TreeLocks } from '@/components/sidebar/drop/tree-drop-targets'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { ActiveSession } from '@/core/entities/selection/active-session'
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
import { runExtensionRowAction } from '@/features/window/row-commands/extension-row-command'
import { moveRow } from '@/features/window/row-commands/row-move'
import type { SpaceRef } from '@/features/window/row-commands/tree-calls'
import { CORE_ROW_ACTION, extensionRowActions } from '@/features/window/space-rows/row-menu'
import type { RowFacts, SpaceRows } from '@/features/window/space-rows/space-rows'

type RowIntent = Extract<NativeChromeIntent, { type: 'rowAction' | 'moveRow' }>

export interface RowContext {
  space: SpaceRef
  rows: readonly SidebarRow[]
  facts: SpaceRows['facts']
  menus: NativeSidebar['actions']
  contributions: readonly ExtensionContribution[]
  running: ReadonlyMap<string, ActiveSession>
  openThread: (chatId: string) => Promise<void>
  closeList: () => void
}

export function treeLocks(rows: readonly SidebarRow[], facts: SpaceRows['facts']): TreeLocks {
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
  }
}

function runExtension(context: RowContext, row: SidebarRow, facts: RowFacts, actionId: string) {
  const action = extensionRowActions(row, facts, context.contributions).find(
    (held) => held.id === actionId,
  )
  if (!action) return
  const folderId = row.kind === 'folder' || facts.owner !== null ? facts.folder?.id : undefined
  void runExtensionRowAction(action, {
    ...context.space,
    rowId: row.id,
    label: row.label,
    folderId,
    threadId: row.kind === 'chat' ? row.id : undefined,
  })
}

function runMenuAction(context: RowContext, rowId: string, actionId: string): void {
  const row = context.rows.find((held) => held.id === rowId)
  const facts = context.facts.get(rowId)
  const offered = context.menus[rowId]?.some((held) => held.id === actionId && held.enabled)
  if (!row || !facts || !offered) return
  const { space } = context
  switch (actionId) {
    case CORE_ROW_ACTION.newThread:
      context.closeList()
      return void newThread(space, row, facts, context.openThread)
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

function drop(context: RowContext, intent: Extract<RowIntent, { type: 'moveRow' }>): void {
  const { rows, facts, space } = context
  const { rowId, targetId, position } = intent
  const offered = treeDropTargets(rows, rowId, treeLocks(rows, facts))?.targets[targetId]
  if (!offered?.modes[position]) return
  void moveRow(space, rows, facts, { subjectId: rowId, targetId, mode: position })
}

export function runRowIntent(context: RowContext, intent: RowIntent): void {
  if (intent.type === 'moveRow') return drop(context, intent)
  runMenuAction(context, intent.rowId, intent.actionId)
}
