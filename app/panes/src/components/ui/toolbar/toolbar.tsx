'use client'

import type * as React from 'react'

import { Toolbar as ToolbarPrimitive } from '@base-ui/react/toolbar'

import { cn } from '@/lib/styling/class-names'

export function Toolbar({
  className,
  ...props
}: React.ComponentProps<typeof ToolbarPrimitive.Root>) {
  return (
    <ToolbarPrimitive.Root
      className={cn('relative flex select-none items-center', className)}
      {...props}
    />
  )
}
