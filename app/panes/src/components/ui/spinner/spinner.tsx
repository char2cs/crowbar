import { CircleNotchIcon } from '@phosphor-icons/react'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

const INK = { color: 'inherit' }

export function Spinner({
  className,
  ...props
}: Omit<React.ComponentProps<typeof CircleNotchIcon>, 'color' | 'style'>): React.ReactElement {
  return (
    <CircleNotchIcon
      aria-label="Loading"
      className={cn('animate-spin', className)}
      role="status"
      style={INK}
      {...props}
    />
  )
}
