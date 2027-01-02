import { compareSidebarRows } from '@/components/sidebar/row/drag/row-order'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { SIDEBAR_DROP_POLICY } from '@/components/sidebar/drop/sidebar-drop-policy'
import type { AllowedModes } from '@/components/tree-dnd/allowed-modes'
import type { DropMode } from '@/components/tree-dnd/drop-mode'
import { NO_MODES } from '@/components/tree-dnd/policy/drop-core'

export interface TreeDropTargets {
  subjectId: string
  targets: Record<string, { modes: AllowedModes; band: number }>
}

interface TreeLocks {
  busy: ReadonlySet<string>
  off: ReadonlySet<string>
  frozen: ReadonlySet<string>
  threadless: ReadonlySet<string>
  folderless: ReadonlySet<string>
}

interface Drop {
  subjectId: string
  targetId: string
  mode: DropMode
}

function isInside(
  parents: ReadonlyMap<string, string | null>,
  id: string,
  ancestorId: string,
): boolean {
  const seen = new Set<string>()
  for (let at = parents.get(id); at && !seen.has(at); at = parents.get(at)) {
    if (at === ancestorId) return true
    seen.add(at)
  }
  return false
}

function modesOn(subject: SidebarRow, target: SidebarRow, locks: TreeLocks): AllowedModes {
  if (locks.busy.has(subject.id) || locks.busy.has(target.id)) return NO_MODES
  if (locks.frozen.has(subject.id)) return NO_MODES
  const allowed = SIDEBAR_DROP_POLICY.allowedModes([subject], { ...target, inTree: true })
  const needsFolder = locks.threadless.has(subject.id)
  const holds = (id: string) => !locks.off.has(id) && !(needsFolder && locks.folderless.has(id))
  const beside = target.parentId === null || holds(target.parentId)
  return {
    before: allowed.before && beside,
    after: allowed.after && beside,
    into: allowed.into && holds(target.id),
  }
}

export function treeDropTargets(
  rows: readonly SidebarRow[],
  subjectId: string,
  locks: TreeLocks,
): TreeDropTargets | null {
  const subject = rows.find((row) => row.id === subjectId)
  if (!subject) return null
  const parents = new Map(rows.map((row) => [row.id, row.parentId]))
  const targets: TreeDropTargets['targets'] = {}
  for (const row of rows) {
    const modes = isInside(parents, row.id, subjectId) ? NO_MODES : modesOn(subject, row, locks)
    targets[row.id] = { modes, band: SIDEBAR_DROP_POLICY.edgeBandFor(row.kind) }
  }
  return { subjectId, targets }
}

export function dropSlot(rows: readonly SidebarRow[], { subjectId, targetId, mode }: Drop) {
  const subject = rows.find((row) => row.id === subjectId)
  const target = rows.find((row) => row.id === targetId)
  if (!subject || !target) return null
  const parentId = mode === 'into' ? target.id : target.parentId
  const rest = rows
    .filter((row) => row.parentId === parentId && row.id !== subjectId)
    .sort(compareSidebarRows)
    .map((row) => row.id)
  const beside = rest.indexOf(targetId)
  const after = mode === 'after' ? beside + 1 : beside
  const index = mode === 'into' || beside < 0 ? rest.length : after
  const siblings = [...rest.slice(0, index), subjectId, ...rest.slice(index)]
  return { parentId, from: subject.parentId, index, siblings }
}
