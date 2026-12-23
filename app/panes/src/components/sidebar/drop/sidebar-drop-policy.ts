import { ALL_MODES, EDGE_BAND_HEAVY, NO_MODES } from '@/components/tree-dnd/policy/drop-core'
import type { DropPolicy } from '@/components/tree-dnd/policy/drop-policy'
import type { AllowedModes } from '@/components/tree-dnd/allowed-modes'
import { selectEntityBusy, operationsState } from '@/core/entities/operation/list/operations'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'

type DropTargetRow = SidebarRow & { inRecents?: boolean; inTree?: boolean }

function allowedModes(subjects: readonly SidebarRow[], target: DropTargetRow): AllowedModes {
  if (subjects.length === 0) return NO_MODES
  const ops = operationsState()
  if (subjects.some((s) => s.workspaceId && selectEntityBusy(ops, s.workspaceId))) return NO_MODES
  if (!target.inTree && subjects.some((s) => s.working)) return NO_MODES
  if (subjects.some((s) => s.id === target.id)) return NO_MODES
  const movable = target.inTree || subjects.every((s) => s.kind === 'chat')
  return movable ? ALL_MODES : NO_MODES
}

export const SIDEBAR_DROP_POLICY: DropPolicy<SidebarRow, DropTargetRow> = {
  allowedModes,
  edgeBandFor: () => EDGE_BAND_HEAVY,
}
