import { cn } from '@/lib/styling/class-names'

interface TabTitleProps {
  displayName: string
  isActive: boolean
  isPreview: boolean | undefined
}

export function TabTitle({ displayName, isActive, isPreview }: TabTitleProps) {
  return (
    <span
      className={cn(
        'ui-font text-[length:calc(13px*var(--app-ui-scale))] min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap',
        !isActive && 'text-muted-foreground',
        isPreview && 'italic',
      )}
    >
      {displayName}
    </span>
  )
}
