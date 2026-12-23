import { PushPin as Pin, X } from '@phosphor-icons/react'
import type { MouseEvent } from 'react'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

interface TabCloseButtonProps {
  bufferId: string
  isPinned: boolean | undefined
  isActive: boolean
  onClose: (id: string) => void
  onUnpin: (id: string) => void
}

export function TabCloseButton({
  bufferId,
  isPinned,
  isActive,
  onClose,
  onUnpin,
}: TabCloseButtonProps) {
  const handleClick = (e: MouseEvent) => {
    e.stopPropagation()
    const act = isPinned ? onUnpin : onClose
    act(bufferId)
  }
  return (
    <Button
      variant="ghost"
      data-no-dnd
      onClick={handleClick}
      className={cn(
        'absolute inset-y-0 my-auto right-1.5 !size-5 !min-h-0 !min-w-0 grid place-items-center cursor-pointer select-none !rounded-md !p-0 text-muted-foreground transition-opacity',
        isPinned || isActive ? 'opacity-60' : 'opacity-0 group-hover/tab:opacity-60',
      )}
      tooltip={isPinned ? 'Unpin tab' : 'Close'}
      tooltipSide="bottom"
      shortcut={isPinned ? undefined : 'mod+w'}
      tabIndex={-1}
      draggable={false}
    >
      {isPinned ? (
        <Pin className="pointer-events-none select-none size-3.5 fill-current text-secondary" />
      ) : (
        <X className="pointer-events-none select-none size-3" />
      )}
    </Button>
  )
}
