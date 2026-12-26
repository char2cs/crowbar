'use client'

import { Select as SelectPrimitive } from '@base-ui/react/select'
import type * as React from 'react'
import { cn } from '@/lib/styling/class-names'

export function SelectValue({
  className,
  ...props
}: SelectPrimitive.Value.Props): React.ReactElement {
  return (
    <SelectPrimitive.Value
      className={cn('flex-1 truncate data-placeholder:text-muted-foreground', className)}
      data-slot="select-value"
      {...props}
    />
  )
}
