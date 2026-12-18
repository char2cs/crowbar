'use client'

import type { ReactNode } from 'react'
import { type PlateElementProps } from 'platejs/react'
import { cn } from '@/lib/styling/class-names'

export function TodoLi(props: PlateElementProps & { lineBreakBadge?: ReactNode }) {
  return (
    <li
      className={cn(
        'list-none',
        (props.element.checked as boolean) && 'text-muted-foreground line-through',
      )}
    >
      {props.children}
      {props.lineBreakBadge}
    </li>
  )
}
