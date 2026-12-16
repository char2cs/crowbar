import { ChatsCircle, Folder } from '@phosphor-icons/react'
import { cn } from '@/lib/utils'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import {
  ROW_BASE,
  ROW_GLYPH_BOX,
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_INDENT_TRANSITION,
  ROW_NEST_TARGET,
} from '@/components/layout/workspace-row-base'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import { rowBoxStyle, rowGlyphStyle, useRowMetrics } from '@/components/sidebar/lib/row-metrics'

interface SidebarRowProps {
  row: SidebarRowType
  onOpen: (id: string) => void
  dragProps?: Record<string, string | undefined>
  isDragging?: boolean
  isNestTarget?: boolean
  onPointerDownDrag?: (e: React.PointerEvent) => void
  hasViewIdle?: boolean
  folded?: boolean
  tab?: 'tab' | 'tab-member'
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
  const Glyph = row.kind === 'folder' ? Folder : ChatsCircle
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
        className={cn(
          ROW_BASE,
          isNestTarget ? ROW_NEST_TARGET : ROW_INACTIVE,
          !isNestTarget && hasViewIdle && row.hasView && ROW_HAS_VIEW_IDLE,
          isDragging && 'opacity-40',
          'group mx-0 my-0 h-8 px-1',
        )}
        onClick={(e) => {
          e.currentTarget.blur()
          onOpen(row.id)
        }}
        onPointerDown={onPointerDownDrag}
        onKeyDown={(e) => {
          if (e.target !== e.currentTarget) return
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault()
            onOpen(row.id)
          }
        }}
      >
        {(tab !== 'tab-member' || row.working) && (
          <span className={ROW_GLYPH_BOX} style={rowGlyphStyle(metrics)}>
            {row.working ? (
              <FlickerSpinner className="size-3.5" />
            ) : (
              <Glyph aria-hidden="true" className="size-4" weight="regular" />
            )}
          </span>
        )}
        <span
          data-sidebar-row-label=""
          className={cn(
            'min-w-0 flex-1 truncate',
            row.labelProvisional && 'italic',
            row.hasView && !hasViewIdle && 'text-muted-foreground',
          )}
        >
          {row.label}
        </span>
      </div>
    </div>
  )
}
