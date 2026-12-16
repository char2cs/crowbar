import { ChatsCircle } from '@phosphor-icons/react'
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

interface SidebarRowProps {
  row: SidebarRowType
  onOpen: (id: string) => void
  dragProps?: Record<string, string | undefined>
  isDragging?: boolean
  isNestTarget?: boolean
  onPointerDownDrag?: (e: React.PointerEvent) => void
  hasViewIdle?: boolean
  tab: 'tab' | 'tab-member'
}

export function SidebarRow({
  row,
  onOpen,
  dragProps,
  isDragging,
  isNestTarget,
  onPointerDownDrag,
  hasViewIdle,
  tab,
}: SidebarRowProps) {
  return (
    <div className={ROW_INDENT_TRANSITION}>
      <div
        role="tab"
        aria-selected={!row.hasView}
        aria-label={row.label}
        tabIndex={0}
        data-sidebar-row-id={row.id}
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
          <span className={ROW_GLYPH_BOX}>
            {row.working ? (
              <FlickerSpinner className="size-3.5" />
            ) : (
              <ChatsCircle aria-hidden="true" className="size-4" weight="regular" />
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
