'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

export function DialogViewport({
  className,
  ...props
}: DialogPrimitive.Viewport.Props): React.ReactElement {
  return (
    <DialogPrimitive.Viewport
      className={cn(
        'fixed inset-0 z-50 grid grid-rows-[1fr_auto_3fr] justify-items-center p-4',
        className,
      )}
      data-slot="dialog-viewport"
      {...props}
    />
  )
}
