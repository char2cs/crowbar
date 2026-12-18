'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

const LABEL = 'label'
const LABEL_CLASS =
  'inline-flex items-center gap-2 font-medium text-base/4.5 text-foreground sm:text-sm/4'

export function Label({
  className,
  render,
  ...props
}: useRender.ComponentProps<typeof LABEL>): React.ReactElement {
  const defaultProps = { className: cn(LABEL_CLASS, className), 'data-slot': LABEL }

  return useRender({
    defaultTagName: LABEL,
    props: mergeProps<typeof LABEL>(defaultProps, props),
    render,
  })
}
