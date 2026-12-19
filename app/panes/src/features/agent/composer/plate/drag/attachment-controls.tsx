import { DotsSixVerticalIcon, TrashIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachment-controls.tsx
import { Button } from '@/components/ui/button/button'
import type { AttachmentHandleProps } from '@/features/agent/composer/plate/drag/attachment-handle-props'
import { cn } from '@/lib/styling/class-names'
=======
import { Button } from '@/components/ui/button/button'
import type { AttachmentHandleProps } from '@/features/agent/composer/plate/drag/attachment-handle-props'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/drag/attachment-controls.tsx

const ATTACHMENT_BUTTON_OPAQUE_BG = cn(
  'bg-popover dark:bg-popover',
  'hover:bg-popover dark:hover:bg-popover',
  'data-pressed:bg-popover dark:data-pressed:bg-popover',
)

function AttachmentDragHandle({ handleProps }: { handleProps?: AttachmentHandleProps }) {
  return (
    <div contentEditable={false} className="contents">
      <Button
        {...handleProps}
        variant="outline"
        size="icon-xs"
        aria-label="Reorder this attachment"
        className={cn(
          ATTACHMENT_BUTTON_OPAQUE_BG,
          'focus-visible:ring-0 focus-visible:ring-offset-0',
          'cursor-grab touch-none active:cursor-grabbing',
        )}
      >
        <DotsSixVerticalIcon className="text-muted-foreground" />
      </Button>
    </div>
  )
}

function AttachmentDeleteButton({ onDelete }: { onDelete: () => void }) {
  return (
    <Button
      variant="outline"
      size="icon-xs"
      aria-label="Remove this attachment"
      className={cn(
        ATTACHMENT_BUTTON_OPAQUE_BG,
        'focus-visible:ring-0 focus-visible:ring-offset-0',
      )}
      onClick={onDelete}
    >
      <TrashIcon className="text-muted-foreground" />
    </Button>
  )
}

export function AttachmentControls({
  handleProps,
  onDelete,
}: {
  handleProps?: AttachmentHandleProps
  onDelete: () => void
}) {
  return (
    <div
      contentEditable={false}
      className="attachment-controls -translate-x-1/2 absolute top-1 left-1/2 z-51 flex flex-row items-center gap-1 opacity-0 transition-opacity duration-100 group-hover/attachment:opacity-100"
    >
      <AttachmentDragHandle handleProps={handleProps} />
      <AttachmentDeleteButton onDelete={onDelete} />
    </div>
  )
}
