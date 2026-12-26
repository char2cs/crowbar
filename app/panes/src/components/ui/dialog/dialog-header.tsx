'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

const DIV = 'div'

const HEADER_CLASS =
  'flex flex-col gap-2 p-6 in-[[data-slot=dialog-popup]:has([data-slot=dialog-panel])]:pb-3 max-sm:pb-4'

export function DialogHeader({
  className,
  render,
  ...props
}: useRender.ComponentProps<typeof DIV>): React.ReactElement {
  const defaultProps = { className: cn(HEADER_CLASS, className), 'data-slot': 'dialog-header' }

  return useRender({
    defaultTagName: DIV,
    props: mergeProps<typeof DIV>(defaultProps, props),
    render,
  })
}
