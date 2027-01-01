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
        'fixed inset-x-0 top-0 z-50 grid h-(--visible-height,100%) grid-rows-[1fr_auto_3fr] justify-items-center p-4',
        className,
      )}
      data-slot="dialog-viewport"
      {...props}
    />
  )
}
