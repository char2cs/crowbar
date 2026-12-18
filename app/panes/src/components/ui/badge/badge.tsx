'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import type { BadgeProps } from '@/components/ui/badge/badge-props'
import { badgeVariants } from '@/components/ui/badge/badge-variants'
import { cn } from '@/lib/styling/class-names'

const SPAN = 'span'

export function Badge({
  className,
  variant,
  size,
  render,
  ...props
}: BadgeProps): React.ReactElement {
  const defaultProps = {
    className: cn(badgeVariants({ className, size, variant })),
    'data-slot': 'badge',
  }

  return useRender({
    defaultTagName: SPAN,
    props: mergeProps<typeof SPAN>(defaultProps, props),
    render,
  })
}
