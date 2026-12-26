'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

const DIV = 'div'
const DEFAULT = 'default'

const FOOTER_CLASS =
  'flex flex-col-reverse gap-2 px-6 sm:flex-row sm:justify-end sm:rounded-b-[calc(var(--radius-2xl)-1px)]'
const VARIANT_CLASS = {
  [DEFAULT]: 'border-t bg-muted/72 py-4',
  bare: 'in-[[data-slot=dialog-popup]:has([data-slot=dialog-panel])]:pt-3 pt-4 pb-6',
}

export function DialogFooter({
  className,
  variant = DEFAULT,
  render,
  ...props
}: useRender.ComponentProps<typeof DIV> & {
  variant?: keyof typeof VARIANT_CLASS
}): React.ReactElement {
  const defaultProps = {
    className: cn(FOOTER_CLASS, VARIANT_CLASS[variant], className),
    'data-slot': 'dialog-footer',
  }

  return useRender({
    defaultTagName: DIV,
    props: mergeProps<typeof DIV>(defaultProps, props),
    render,
  })
}
