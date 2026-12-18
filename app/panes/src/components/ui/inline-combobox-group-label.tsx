'use client'

import type * as React from 'react'

import { ComboboxGroupLabel } from '@ariakit/react'

import { cn } from '@/lib/styling/class-names'

export function InlineComboboxGroupLabel({
  className,
  ...props
}: React.ComponentProps<typeof ComboboxGroupLabel>) {
  return (
    <ComboboxGroupLabel
      {...props}
      className={cn('mt-1.5 mb-2 px-3 font-medium text-muted-foreground text-xs', className)}
    />
  )
}
