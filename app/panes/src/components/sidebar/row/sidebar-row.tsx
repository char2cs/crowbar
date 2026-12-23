import type { KeyboardEvent, MouseEvent, PointerEvent } from 'react'
import { ChatsCircle, Folder } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import {
  ROW_BASE,
  ROW_GLYPH_BOX,
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_INDENT_TRANSITION,
  ROW_NEST_TARGET,
} from '@/components/layout/sidebar-panel/workspace-row-base'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import { rowBoxStyle, rowGlyphStyle, useRowMetrics } from '@/components/sidebar/row/row-metrics'

type RowTabKind = 'tab' | 'tab-member'

interface SidebarRowProps {
  row: SidebarRowType
  onOpen: (id: string) => void
  dragProps?: Record<string, string | undefined>
  isDragging?: boolean
  isNestTarget?: boolean
  onPointerDownDrag?: (e: PointerEvent) => void
  hasViewIdle?: boolean
  folded?: boolean
  tab?: RowTabKind
}

function rowClassName({
  isNestTarget,
  hasViewIdle,
  hasView,
  isDragging,
}: Pick<SidebarRowProps, 'isNestTarget' | 'hasViewIdle' | 'isDragging'> & {
  hasView: boolean
}) {
  return cn(
    ROW_BASE,
    isNestTarget ? ROW_NEST_TARGET : ROW_INACTIVE,
    !isNestTarget && hasViewIdle && hasView && ROW_HAS_VIEW_IDLE,
    isDragging && 'opacity-40',
    'group mx-0 my-0 h-8 px-1',
  )
}

function isActivation(e: KeyboardEvent<HTMLDivElement>) {
  return e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')
}

function RowGlyph({ row, tab }: { row: SidebarRowType; tab?: RowTabKind }) {
  const metrics = useRowMetrics()
  const Glyph = row.kind === 'folder' ? Folder : ChatsCircle
  if (tab === 'tab-member' && !row.working) return null
  return (
    <span className={ROW_GLYPH_BOX} style={rowGlyphStyle(metrics)}>
      {row.working ? (
        <FlickerSpinner className="size-3.5" />
      ) : (
        <Glyph aria-hidden="true" className="size-4" weight="regular" />
      )}
    </span>
  )
}

function RowLabel({ row, hasViewIdle }: { row: SidebarRowType; hasViewIdle?: boolean }) {
  return (
    <span
      data-sidebar-row-label=""
      className={cn(
        'min-w-0 flex-1 truncate',
        row.labelProvisional && 'italic',
        row.hasView && !hasViewIdle && 'text-muted-foreground',
      )}
    >
      {row.label}
      {row.failure && <span className="ml-1.5 text-xs text-destructive">{row.failure}</span>}
    </span>
  )
}

export function SidebarRow({
  row,
  onOpen,
  dragProps,
  isDragging,
  isNestTarget,
  onPointerDownDrag,
  hasViewIdle,
  folded,
  tab,
}: SidebarRowProps) {
  const metrics = useRowMetrics()
  const handleClick = (e: MouseEvent<HTMLDivElement>) => {
    e.currentTarget.blur()
    onOpen(row.id)
  }
  const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (!isActivation(e)) return
    e.preventDefault()
    onOpen(row.id)
  }
  return (
    <div className={ROW_INDENT_TRANSITION}>
      <div
        role={tab ? 'tab' : 'button'}
        aria-selected={tab ? !row.hasView : undefined}
        aria-expanded={folded === undefined ? undefined : !folded}
        aria-label={row.label}
        tabIndex={0}
        data-sidebar-row-id={row.id}
        style={rowBoxStyle(metrics)}
        {...dragProps}
        className={rowClassName({ isNestTarget, hasViewIdle, hasView: row.hasView, isDragging })}
        onClick={handleClick}
        onPointerDown={onPointerDownDrag}
        onKeyDown={handleKeyDown}
      >
        <RowGlyph row={row} tab={tab} />
        <RowLabel row={row} hasViewIdle={hasViewIdle} />
      </div>
    </div>
  )
}
