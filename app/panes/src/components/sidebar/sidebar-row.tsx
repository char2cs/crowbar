import type { KeyboardEvent, MouseEvent, PointerEvent } from 'react'
import { cn } from '@/lib/utils'
import {
  ROW_BASE,
  ROW_GLYPH_BOX,
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_INDENT_TRANSITION,
  ROW_NEST_TARGET,
  ROW_SUB_ACTION_HOVER,
  ROW_SUB_ACTION_INVERTED,
  ROW_SUBLABEL,
  ROW_SUBLABEL_ADD,
  ROW_SUBLABEL_DEL,
} from '@/components/layout/workspace-row-base'
import { formatChangeCount } from '@/components/layout/format-change-count'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import { performRenameRow } from '@/components/sidebar/lib/row-actions'
import { InlineRenameInput } from '@/components/sidebar/inline-rename-input'
import { BranchOutInput } from '@/components/sidebar/branch-out-input'
import { treeUiStore, useTreeUi } from '@/features/workspace/tree/tree-ui-store'
import { SidebarRowActions } from '@/components/sidebar/sidebar-row-actions'
import { SidebarRowGlyph } from '@/components/sidebar/sidebar-row-glyph'
import { OperationSidebarRow } from '@/components/sidebar/operation-sidebar-row'
import { RemovingSidebarRow } from '@/components/sidebar/sidebar-row-removing'
import { useChatField } from '@/features/agent/hooks/use-chat-entity'
import {
  rowBoxStyle,
  rowGlyphStyle,
  rowIndent,
  rowSubStyle,
  rowTitleStyle,
  useRowMetrics,
  type RowMetrics,
} from '@/components/sidebar/lib/row-metrics'

interface SidebarRowProps {
  row: SidebarRowType
  depth: number
  onOpen: (id: string) => void
  onTrash?: (id: string) => void
  onClose?: (id: string) => void
  onCreate?: (id: string, kind: 'workspace' | 'thread') => void
  onToggleFold?: (id: string) => void
  folded?: boolean
  dragProps?: Record<string, string | undefined>
  isDragging?: boolean
  isNestTarget?: boolean
  onPointerDownDrag?: (e: PointerEvent) => void
  inlineRenameDisabled?: boolean
  hasViewIdle?: boolean
  activeGround?: boolean
  tab?: 'tab' | 'tab-member'
}

const BRANCH_KIND = 'branch'
const INVERTED_TEXT = 'text-foreground-inverse'

interface RowState {
  metrics: RowMetrics | null
  renaming: boolean
  branching: boolean
  pendingMove: string | null
  isProjectHome: boolean
  isReadOnlyHeader: boolean
  showBranchSecondLine: boolean
}

function useRowState({ row, inlineRenameDisabled, tab }: SidebarRowProps): RowState {
  const metrics = useRowMetrics()
  const renaming = useTreeUi(
    (s) =>
      s.renaming === row.id &&
      (inlineRenameDisabled ? s.renamingRole === 'recents' : s.renamingRole !== 'recents'),
  )
  const branching = useTreeUi((s) => !inlineRenameDisabled && s.branching === row.id)
  const pendingMove = useChatField(row.id, (c) =>
    c?.pendingMove ? (c.pendingMove.label ?? '') : null,
  )
  const isBranch = row.kind === BRANCH_KIND
  const isProjectHome = isBranch && row.repoIcon !== undefined && !inlineRenameDisabled
  const isReadOnlyHeader = !isProjectHome && isBranch && !!row.repoIcon
  const showBranchSecondLine =
    !tab &&
    isBranch &&
    row.repoIcon === undefined &&
    !row.locked &&
    !!row.branchName &&
    row.label !== row.branchName
  return {
    metrics,
    renaming,
    branching,
    pendingMove,
    isProjectHome,
    isReadOnlyHeader,
    showBranchSecondLine,
  }
}

function rowClassName({
  isNestTarget,
  activeGround,
  hasViewIdle,
  row,
  isDragging,
  tab,
}: SidebarRowProps): string {
  return cn(
    ROW_BASE,
    isNestTarget ? ROW_NEST_TARGET : ROW_INACTIVE,
    !isNestTarget && activeGround && INVERTED_TEXT,
    !isNestTarget && hasViewIdle && row.hasView && ROW_HAS_VIEW_IDLE,
    isDragging && 'opacity-40',
    'group',
    tab && 'mx-0 my-0',
    tab && 'h-8 px-1',
  )
}

function confirmRename(row: SidebarRowType, name: string): void {
  treeUiStore.getState().stopRenaming()
  if (name !== row.label) void performRenameRow(row.id, name)
}

function RowGlyph({ row, tab, folded, activeGround, state }: RowPartProps) {
  if (tab === 'tab-member' && !row.working) return null
  const { metrics, isProjectHome, isReadOnlyHeader } = state
  return (
    <span
      className={cn(
        ROW_GLYPH_BOX,
        isProjectHome && 'size-5',
        metrics && '[&_svg]:size-full',
        metrics && isReadOnlyHeader && '[&>*]:size-full',
      )}
      style={rowGlyphStyle(metrics)}
    >
      <SidebarRowGlyph
        row={row}
        isProjectHome={isProjectHome}
        readOnlyHeader={isReadOnlyHeader}
        expanded={!folded}
        activeGround={activeGround}
      />
    </span>
  )
}

interface RowPartProps extends SidebarRowProps {
  state: RowState
}

function BranchedLabel({ row, hasViewIdle, activeGround, state }: RowPartProps) {
  return (
    <span
      data-sidebar-row-label=""
      className={cn(
        'flex min-w-0 flex-1 flex-col justify-center',
        row.hasView && !hasViewIdle && !activeGround && 'text-muted-foreground',
      )}
    >
      <span
        className={cn('truncate', row.labelProvisional && 'italic')}
        style={rowTitleStyle(state.metrics)}
      >
        {row.label}
      </span>
      <BranchSecondLine row={row} activeGround={activeGround} metrics={state.metrics} />
    </span>
  )
}

function MovingLabel({ row, activeGround, state }: RowPartProps) {
  const { metrics, pendingMove } = state
  return (
    <span data-sidebar-row-label="" className="flex min-w-0 flex-1 flex-col justify-center">
      <span className="truncate" style={rowTitleStyle(metrics)}>
        {row.label}
      </span>
      <span
        className={cn(ROW_SUBLABEL, activeGround && INVERTED_TEXT)}
        style={rowSubStyle(metrics)}
      >
        {pendingMove ? `Moving to ${pendingMove} after this turn` : 'Moving after this turn'}
      </span>
    </span>
  )
}

function PlainLabel({ row, tab, hasViewIdle, activeGround }: RowPartProps) {
  return (
    <span
      data-sidebar-row-label=""
      className={cn(
        'min-w-0 flex-1 truncate',
        row.kind === BRANCH_KIND && !tab && 'font-mono',
        row.labelProvisional && 'italic',
        row.hasView && !hasViewIdle && !activeGround && 'text-muted-foreground',
      )}
    >
      {row.label}
    </span>
  )
}

function RowLabel(props: RowPartProps) {
  const { row, tab, state } = props
  if (state.branching) return <BranchOutInput row={row} />
  if (state.renaming) {
    return (
      <InlineRenameInput
        defaultValue={row.label}
        mono={row.kind === BRANCH_KIND && !state.showBranchSecondLine && !tab}
        onConfirm={(name) => confirmRename(row, name)}
        onCancel={() => treeUiStore.getState().stopRenaming()}
      />
    )
  }
  if (state.showBranchSecondLine) return <BranchedLabel {...props} />
  if (state.pendingMove !== null && !tab) return <MovingLabel {...props} />
  return <PlainLabel {...props} />
}

function RowActions({ row, activeGround, folded, state, ...handlers }: RowPartProps) {
  if (state.branching) return null
  return (
    <SidebarRowActions
      row={row}
      isProjectHome={state.isProjectHome}
      expanded={!folded}
      movePending={state.pendingMove !== null}
      subActionClass={cn(ROW_SUB_ACTION_HOVER, activeGround && ROW_SUB_ACTION_INVERTED)}
      onCreate={handlers.onCreate}
      onTrash={handlers.onTrash}
      onClose={handlers.onClose}
      onToggleFold={handlers.onToggleFold}
    />
  )
}

function useRowHandlers({ row, onOpen }: SidebarRowProps, state: RowState) {
  const editing = state.renaming || state.branching
  const handleClick = (e: MouseEvent<HTMLElement>) => {
    if (editing) return
    e.currentTarget.blur()
    onOpen(row.id)
  }
  const handleKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    if (e.target !== e.currentTarget) return
    if (e.key !== 'Enter' && e.key !== ' ') return
    e.preventDefault()
    onOpen(row.id)
  }
  return { editing, handleClick, handleKeyDown }
}

function StandardRow(props: SidebarRowProps) {
  const { row, depth, dragProps, onPointerDownDrag, tab } = props
  const state = useRowState(props)
  const { editing, handleClick, handleKeyDown } = useRowHandlers(props, state)

  return (
    <div
      className={ROW_INDENT_TRANSITION}
      style={{ marginInlineStart: rowIndent(depth, state.metrics) }}
    >
      <div
        role={tab ? 'tab' : 'treeitem'}
        aria-level={tab ? undefined : depth + 1}
        aria-selected={tab ? !row.hasView : undefined}
        aria-label={row.label}
        tabIndex={0}
        data-sidebar-row-id={row.id}
        {...dragProps}
        style={rowBoxStyle(state.metrics)}
        className={rowClassName(props)}
        onClick={handleClick}
        onPointerDown={editing ? undefined : onPointerDownDrag}
        onKeyDown={handleKeyDown}
      >
        <RowGlyph {...props} state={state} />
        <RowLabel {...props} state={state} />
        <RowActions {...props} state={state} />
      </div>
    </div>
  )
}

export function SidebarRow(props: SidebarRowProps) {
  const { row, depth } = props
  if (row.operation || row.draft) return <OperationSidebarRow row={row} depth={depth} />
  if (row.removal) return <RemovingSidebarRow row={row} depth={depth} removal={row.removal} />
  return <StandardRow {...props} />
}

function BranchSecondLine({
  row,
  activeGround,
  metrics,
}: {
  row: SidebarRowType
  metrics: RowMetrics | null
  activeGround?: boolean
}) {
  const added = row.added ?? 0
  const deleted = row.deleted ?? 0
  return (
    <span className={cn(ROW_SUBLABEL, activeGround && INVERTED_TEXT)} style={rowSubStyle(metrics)}>
      {row.branchName}
      {(added > 0 || deleted > 0) && ' '}
      {added > 0 && <span className={ROW_SUBLABEL_ADD}>+{formatChangeCount(added)}</span>}
      {added > 0 && deleted > 0 && ' '}
      {deleted > 0 && <span className={ROW_SUBLABEL_DEL}>-{formatChangeCount(deleted)}</span>}
    </span>
  )
}
