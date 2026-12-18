import { CaretRight } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'

const CARET_CLASS = 'size-2.5 text-muted-foreground transition-transform duration-150'
const CARET_OPEN_CLASS = cn(CARET_CLASS, 'rotate-90')

export function DirectoryChevron({ isDir, isExpanded }: { isDir: boolean; isExpanded: boolean }) {
  return (
    <span
      aria-hidden="true"
      data-testid="file-tree-chevron"
      className="file-tree-chevron flex size-3.5 shrink-0 items-center justify-center"
    >
      {isDir && (
        <CaretRight weight="bold" className={isExpanded ? CARET_OPEN_CLASS : CARET_CLASS} />
      )}
    </span>
  )
}
