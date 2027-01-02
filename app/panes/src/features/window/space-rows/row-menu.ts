import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { killAgentConfirmation } from '@/features/agent/lib/chat/kill-agent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { rowActions } from '@/features/window/space-rows/extension-row-actions'
import type { threadRemoval } from '@/features/window/space-rows/removal/swept-rows'
import type { RowFacts } from '@/features/window/space-rows/row-facts'

type NativeRowAction = NativeSidebar['actions'][string][number]
type ResolvedAction = ReturnType<typeof rowActions>[number]

const FOLDER = 'folder'

export const CORE_ROW_ACTION = {
  newThread: 'new-thread',
  rename: 'rename',
  newFolder: 'new-folder',
  cancelMove: 'cancel-move',
  killAgent: 'kill-agent',
  remove: 'remove',
} as const

interface MenuContext {
  contributions: readonly ExtensionContribution[]
  moving: boolean
  running: ActiveSession | undefined
  removal: ReturnType<typeof threadRemoval>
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
    plainThread: row.kind === 'chat' && facts.owner === null && !facts.thread?.pendingMove,
    retryable: daemonFailed && !facts.ownerOff,
    decorations: facts.decorations,
  })
}

function coreItems(row: SidebarRow, facts: RowFacts, { moving }: MenuContext): NativeRowAction[] {
  const pathless = facts.owner !== null && !facts.folder?.path
  const unrenamable = row.kind === FOLDER && facts.owner !== null && facts.ownerOff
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
  if (row.kind === FOLDER || !running) return []
  const extra = { destructive: true, confirm: killAgentConfirmation(running) }
  return [item(CORE_ROW_ACTION.killAgent, 'Kill agent', 'Prohibit', extra)]
}

function removalMessage({ kind, label }: SidebarRow, { takes, keeps }: MenuContext['removal']) {
  if (kind === FOLDER) return `${label}\n\nWhat is inside moves up a level.`
  const said = [
    ...(takes ? ['The threads below it are removed too.'] : []),
    ...(keeps ? ['Threads with their own folder move up a level.'] : []),
  ]
  return said.length > 0 ? `${label}\n\n${said.join(' ')}` : label
}

function removeItem(row: SidebarRow, facts: RowFacts, context: MenuContext): NativeRowAction[] {
  if (facts.owner !== null) return []
  const confirm = {
    title: `Remove ${row.kind === FOLDER ? 'folder' : 'thread'}?`,
    message: removalMessage(row, context.removal),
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
    ...extension.flatMap((action) => (early.has(action) ? [] : [native(action)])),
  ]
}

export function rowMenu(row: SidebarRow, facts: RowFacts, context: MenuContext): NativeRowAction[] {
  const { contributions, running } = context
  if (!facts.ready) return []
  const extension = extensionRowActions(row, facts, contributions)
  const menu = [
    ...placed(coreItems(row, facts, context), extension),
    ...killItem(row, running),
    ...removeItem(row, facts, context),
  ]
  return [...menu.filter((held) => !held.destructive), ...menu.filter((held) => held.destructive)]
}
