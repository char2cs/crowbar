'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import * as React from 'react'
import { SegmentedControlContext } from '@/components/ui/segmented-control/segmented-control-context'
import type { SegmentedControlSize } from '@/components/ui/segmented-control/segmented-control-size'
import { cn } from '@/lib/styling/class-names'

const BUTTON = 'button'

const itemSizeClassNames: Record<SegmentedControlSize, string> = {
  default: 'h-8.5 px-[calc(--spacing(2.5)-1px)] sm:h-7.5',
  lg: 'h-9.5 px-[calc(--spacing(3)-1px)] sm:h-8.5',
  sm: 'h-7.5 px-[calc(--spacing(2)-1px)] sm:h-6.5',
}

const ITEM_CLASS =
  "relative inline-flex shrink-0 cursor-pointer select-none items-center justify-center gap-1.5 whitespace-nowrap rounded-md border border-transparent font-medium text-base text-muted-foreground/72 outline-2 outline-transparent transition-[color,outline-color] hover:text-muted-foreground focus-visible:outline-ring data-disabled:pointer-events-none data-disabled:opacity-64 data-active:text-foreground sm:text-sm [&_svg:not([class*='size-'])]:size-4 [&_svg]:pointer-events-none [&_svg]:shrink-0"

export function SegmentedControlItem({
  className,
  render,
  size,
  ...props
}: useRender.ComponentProps<typeof BUTTON> & { size?: SegmentedControlSize }): React.ReactElement {
  const contextSize = React.useContext(SegmentedControlContext)
  const resolvedSize = size ?? contextSize
  const defaultProps = {
    className: cn(ITEM_CLASS, itemSizeClassNames[resolvedSize], className),
    'data-slot': 'segmented-control-item',
    ...(render ? {} : { type: BUTTON as 'button' }),
  }

  return useRender({
    defaultTagName: BUTTON,
    props: mergeProps<typeof BUTTON>(defaultProps, props),
    render,
  })
}
