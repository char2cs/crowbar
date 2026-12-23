import { createContext, use, type ReactNode } from 'react'
import { useDraggable } from '@dnd-kit/core'
import { ROW_NEST_TARGET } from '@/components/sidebar/workspace-row-base'
import type { DropMode } from '@/components/tree-dnd/drop-mode'
import { cn } from '@/lib/styling/class-names'

interface Hit {
  id: string
  mode: DropMode
}

export const DragContext = createContext<{ hit: Hit | null; claimed: boolean }>({
  hit: null,
  claimed: false,
})

const LINE = cn(
  'pointer-events-none absolute right-0.5 left-2 h-0.5 rounded-full bg-sidebar-drop-line',
  "before:absolute before:top-1/2 before:-left-1.5 before:size-1 before:-translate-x-0.5 before:-translate-y-1/2 before:rounded-full before:border-2 before:border-sidebar-drop-line before:content-['']",
)

const DROP_MARK_CLASS: Record<DropMode, string> = {
  into: cn('pointer-events-none absolute inset-0 rounded-lg border opacity-100', ROW_NEST_TARGET),
  before: cn(LINE, 'top-0'),
  after: cn(LINE, 'bottom-0'),
}

interface DraggableRowProps {
  id: string
  menuOnly?: boolean
  children: ReactNode
}

export function DraggableRow({ id, menuOnly, children }: DraggableRowProps) {
  const { setNodeRef, listeners, attributes, isDragging } = useDraggable({
    id: menuOnly ? `menu:${id}` : id,
    data: { rowId: id, menuOnly: !!menuOnly },
  })
  const { hit, claimed } = use(DragContext)
  const mode = hit?.id === id ? hit.mode : null
  const { role: _role, tabIndex: _tabIndex, ...aria } = attributes
  return (
    <div
      ref={setNodeRef}
      {...listeners}
      {...aria}
      data-held-row=""
      data-menu-only={menuOnly ? '' : undefined}
      className={cn('relative', isDragging && claimed && 'opacity-40')}
    >
      {children}
      {mode && <div data-drop-indicator={mode} className={DROP_MARK_CLASS[mode]} />}
    </div>
  )
}
