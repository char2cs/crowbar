<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachment-drop-line.tsx
import { DROP_LINE, type DropLine } from '@/features/agent/composer/plate/move/drop-line'
import { cn } from '@/lib/styling/class-names'
=======
import { DROP_LINE, type DropLine } from '@/features/agent/composer/plate/move/drop-line'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/drag/attachment-drop-line.tsx

export function AttachmentDropLine({ line }: { line: DropLine | undefined }) {
  if (!line) return null
  return (
    <div
      data-line={line}
      className={cn(
        'absolute inset-x-0 left-2 z-50 h-0.5 bg-brand/50',
        line === DROP_LINE.top ? '-top-px' : '-bottom-px',
      )}
    />
  )
}
