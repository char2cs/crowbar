import type React from 'react'
import Keybinding from '@/components/ui/decoration/keybinding'
import type { TooltipSide } from '@/components/ui/tooltip/tooltip-side'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

export const tooltipContentPrimary =
  'w-fit text-balance rounded-md bg-primary px-3 py-1.5 text-primary-foreground text-xs'

interface TooltipProps {
  content: string
  children: React.ReactNode
  side?: TooltipSide
  shortcut?: string
  className?: string
  triggerClassName?: string
}

export default function Tooltip({
  content,
  children,
  side = 'top',
  shortcut,
  className,
  triggerClassName,
}: TooltipProps) {
  const trigger = (
    <span className={cn('inline-flex items-center', triggerClassName)}>{children}</span>
  )

  return (
    <WithTooltip
      trigger={trigger}
      content={
        <>
          {content}
          {shortcut && <Keybinding binding={shortcut} />}
        </>
      }
      side={side}
      className={cn(shortcut && 'flex items-center gap-2', className)}
    />
  )
}
