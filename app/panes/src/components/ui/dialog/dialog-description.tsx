'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

export function DialogDescription({
  className,
  ...props
}: DialogPrimitive.Description.Props): React.ReactElement {
  return (
    <DialogPrimitive.Description
      className={cn('text-muted-foreground text-sm', className)}
      data-selectable
      data-slot="dialog-description"
      {...props}
    />
  )
}
