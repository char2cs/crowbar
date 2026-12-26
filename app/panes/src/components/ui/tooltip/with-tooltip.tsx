import { Tooltip as TooltipPrimitive } from '@base-ui/react/tooltip'
import type React from 'react'
import type { TooltipSide } from '@/components/ui/tooltip/tooltip-side'
import { cn } from '@/lib/styling/class-names'

const TOOLTIP_CONTENT_BASE =
  'ui-text-sm pointer-events-none whitespace-nowrap rounded-lg border border-border/70 bg-card/95 px-2.5 py-1.5 text-foreground shadow-lg backdrop-blur-sm animate-in fade-in-0 data-closed:animate-out data-closed:fade-out-0 data-[side=bottom]:slide-in-from-top-1 data-[side=left]:slide-in-from-right-1 data-[side=right]:slide-in-from-left-1 data-[side=top]:slide-in-from-bottom-1'

export const TOOLTIP_DELAY_MS = 150
const DEFAULT_SIDE_OFFSET = 6
const COLLISION_PADDING = 8

type WithTooltipProps = {
  trigger: React.ReactElement
  content: React.ReactNode
  side?: TooltipSide
  sideOffset?: number
  delay?: number
  className?: string
  popupClassName?: string
}

export function WithTooltip({
  trigger,
  content,
  side = 'top',
  sideOffset = DEFAULT_SIDE_OFFSET,
  delay = TOOLTIP_DELAY_MS,
  className,
  popupClassName,
}: WithTooltipProps) {
  return (
    <TooltipPrimitive.Root disableHoverablePopup>
      <TooltipPrimitive.Trigger delay={delay} render={trigger} />
      <TooltipPrimitive.Portal>
        <TooltipPrimitive.Positioner
          side={side}
          sideOffset={sideOffset}
          collisionPadding={COLLISION_PADDING}
          className="z-[99999]"
        >
          <TooltipPrimitive.Popup
            className={cn(popupClassName ?? TOOLTIP_CONTENT_BASE, className)}
            data-slot="tooltip-content"
          >
            {content}
          </TooltipPrimitive.Popup>
        </TooltipPrimitive.Positioner>
      </TooltipPrimitive.Portal>
    </TooltipPrimitive.Root>
  )
}
