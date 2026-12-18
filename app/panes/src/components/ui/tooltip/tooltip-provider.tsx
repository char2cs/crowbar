import { Tooltip as TooltipPrimitive } from '@base-ui/react/tooltip'
import type React from 'react'
import { TOOLTIP_DELAY_MS } from '@/components/ui/tooltip/with-tooltip'

export function TooltipProvider({ children }: { children: React.ReactNode }) {
  return (
    <TooltipPrimitive.Provider delay={TOOLTIP_DELAY_MS} timeout={0}>
      {children}
    </TooltipPrimitive.Provider>
  )
}
