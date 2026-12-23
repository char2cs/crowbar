import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { killAgentConfirmation } from '@/features/agent/lib/chat/kill-agent'
import type { NativeRowAction } from '@/features/window/native-chrome/screen/native-sidebar'
import { rowActions, type ResolvedAction } from '@/features/window/space-rows/extension-row-actions'
import type { RowFacts } from '@/features/window/space-rows/space-rows'

export const CORE_ROW_ACTION = {
  newThread: 'new-thread',
  rename: 'rename',
  newFolder: 'new-folder',
  cancelMove: 'cancel-move',
  killAgent: 'kill-agent',
  remove: 'remove',
} as const

export interface MenuContext {
  contributions: readonly ExtensionContribution[]
  moving: boolean
  running: ActiveSession | undefined
}

const BEFORE = 'before:'

type Extra = Partial<Pick<NativeRowAction, 'destructive' | 'enabled' | 'confirm'>>

function item(id: string, title: string, icon: string, extra: Extra = {}): NativeRowAction {
  return { id, title, icon, destructive: false, enabled: true, confirm: null, ...extra }
}

export function extensionRowActions(
  row: SidebarRow,
  facts: RowFacts,
  contributions: readonly ExtensionContribution[],
): ResolvedAction[] {
  const daemonFailed = facts.failed && Boolean(facts.folder?.state.operation)
  return rowActions(contributions, {
    label: row.label,
    owner: facts.owner,
    retryable: daemonFailed && !facts.ownerOff,
    decorations: facts.decorations,
  })
}

function coreItems(row: SidebarRow, facts: RowFacts, moving: boolean): NativeRowAction[] {
  const pathless = facts.owner !== null && !facts.folder?.path
  const unrenamable = row.kind === 'folder' && facts.owner !== null && facts.ownerOff
  return [
    ...(facts.failed || pathless
      ? []
      : [item(CORE_ROW_ACTION.newThread, 'New thread', 'ArrowElbowDownRight')]),
    ...(facts.locked
      ? []
      : [item(CORE_ROW_ACTION.rename, 'Rename', 'PencilSimpleLine', { enabled: !unrenamable })]),
    ...(facts.ownerOff ? [] : [item(CORE_ROW_ACTION.newFolder, 'New folder', 'Folder')]),
    ...(moving ? [item(CORE_ROW_ACTION.cancelMove, 'Cancel move', 'X')] : []),
  ]
}

function killItem(row: SidebarRow, running: ActiveSession | undefined): NativeRowAction[] {
  if (row.kind === 'folder' || !running) return []
  const extra = { destructive: true, confirm: killAgentConfirmation(running) }
  return [item(CORE_ROW_ACTION.killAgent, 'Kill agent', 'Prohibit', extra)]
}

function removeItem(row: SidebarRow, facts: RowFacts): NativeRowAction[] {
  if (facts.owner !== null) return []
  const isFolder = row.kind === 'folder'
  const confirm = {
    title: `Remove ${isFolder ? 'folder' : 'thread'}?`,
    message: isFolder ? `${row.label}\n\nWhat is inside moves up a level.` : row.label,
  }
  const extra = { destructive: true, confirm }
  return [item(CORE_ROW_ACTION.remove, 'Remove', 'Trash', extra)]
}

function placed(core: NativeRowAction[], extension: ResolvedAction[]): NativeRowAction[] {
  const native = ({ id, label, icon, destructive, enabled, confirm }: ResolvedAction) =>
    item(id, label, icon, { destructive, enabled, confirm })
  const before = (id: string) => extension.filter((action) => action.order === `${BEFORE}${id}`)
  const early = new Set(core.flatMap(({ id }) => before(id)))
  return [
    ...core.flatMap((held) => [...before(held.id).map(native), held]),
    ...extension.filter((action) => !early.has(action)).map(native),
  ]
}

export function rowMenu(
  row: SidebarRow,
  facts: RowFacts,
  { contributions, moving, running }: MenuContext,
): NativeRowAction[] {
  if (!facts.ready) return []
  const extension = extensionRowActions(row, facts, contributions)
  const menu = [
    ...placed(coreItems(row, facts, moving), extension),
    ...killItem(row, running),
    ...removeItem(row, facts),
  ]
  return [...menu.filter((held) => !held.destructive), ...menu.filter((held) => held.destructive)]
}
