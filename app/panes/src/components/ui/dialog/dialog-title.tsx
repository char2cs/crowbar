'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

export function DialogTitle({
  className,
  ...props
}: DialogPrimitive.Title.Props): React.ReactElement {
  return (
    <DialogPrimitive.Title
      className={cn('font-heading font-normal text-xl leading-none', className)}
      data-slot="dialog-title"
      {...props}
    />
  )
}
