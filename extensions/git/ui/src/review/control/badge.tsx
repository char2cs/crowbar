import type { HTMLAttributes } from 'react'
import { classNames } from './class-names'

type BadgeVariant = 'secondary' | 'outline' | 'agent'

interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant
}

export function Badge({ variant = 'secondary', className, ...rest }: BadgeProps) {
  return <span className={classNames('rv-badge', `rv-badge-${variant}`, className)} {...rest} />
}
