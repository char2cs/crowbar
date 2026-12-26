import { DragOverlay } from '@dnd-kit/core'
import { createPortal } from 'react-dom'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { LIFTED } from '@/components/layout/drag-ghost/drag-ghost'
import { cn } from '@/lib/styling/class-names'

const GHOST_CLASS =
  'tab-drag-preview ui-font flex items-center gap-1.5 rounded-lg px-2 py-1 ui-text-xs'

function UnsavedDot({ buffer }: { buffer: PaneContent }) {
  if (buffer.type !== 'editor' || !buffer.isDirty) return null
  return <span className="ml-1 text-muted-foreground">•</span>
}

function BufferGhost({ buffer }: { buffer: PaneContent }) {
  return (
    <div data-drag-overlay="" className={cn(LIFTED, GHOST_CLASS)}>
      <span className="max-w-[200px] truncate text-foreground">
        {buffer.name}
        <UnsavedDot buffer={buffer} />
      </span>
    </div>
  )
}

export function TabDragPreview({ buffer }: { buffer: PaneContent | null }) {
  return createPortal(
    <DragOverlay dropAnimation={null}>
      {buffer ? <BufferGhost buffer={buffer} /> : null}
    </DragOverlay>,
    document.body,
  )
}
