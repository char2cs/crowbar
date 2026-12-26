'use client'

import type * as React from 'react'
import { cn } from '@/lib/styling/class-names'

export function SidebarHeader({
  className,
  ...props
}: React.ComponentProps<'div'>): React.ReactElement {
  return (
    <div
      className={cn('flex flex-col gap-2 pl-3 pr-3 backdrop-blur-sm', className)}
      data-sidebar="header"
      data-slot="sidebar-header"
      {...props}
    />
  )
}
