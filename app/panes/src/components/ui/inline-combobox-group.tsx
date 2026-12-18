'use client'

import type * as React from 'react'

import { ComboboxGroup } from '@ariakit/react'

import { cn } from '@/lib/styling/class-names'

export function InlineComboboxGroup({
  className,
  ...props
}: React.ComponentProps<typeof ComboboxGroup>) {
  return (
    <ComboboxGroup
      {...props}
      className={cn('hidden not-last:border-b py-1.5 [&:has([role=option])]:block', className)}
    />
  )
}
