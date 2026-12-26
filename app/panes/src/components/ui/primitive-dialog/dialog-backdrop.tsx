'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

export function DialogBackdrop({
  className,
  ...props
}: DialogPrimitive.Backdrop.Props): React.ReactElement {
  return (
    <DialogPrimitive.Backdrop
      className={cn(
        'fixed inset-0 z-50 bg-black/32 backdrop-blur-sm transition-all duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0',
        className,
      )}
      data-slot="dialog-backdrop"
      forceRender
      {...props}
    />
  )
}
