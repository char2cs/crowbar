'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { Tabs as TabsPrimitive } from '@base-ui/react/tabs'
import { useRender } from '@base-ui/react/use-render'
import type * as React from 'react'
import { SegmentedControlContext } from '@/components/ui/segmented-control/segmented-control-context'
import type { SegmentedControlSize } from '@/components/ui/segmented-control/segmented-control-size'
import { cn } from '@/lib/styling/class-names'

const DIV = 'div'

const INDICATOR_CLASS =
  '-z-1 absolute bottom-0 left-0 h-(--active-tab-height) w-(--active-tab-width) translate-x-(--active-tab-left) -translate-y-(--active-tab-bottom) rounded-md bg-background shadow-sm/5 transition-[width,translate] duration-200 ease-in-out motion-reduce:transition-none dark:bg-input'

export function SegmentedControl({
  className,
  children,
  render,
  size = 'default',
  ...props
}: useRender.ComponentProps<typeof DIV> & { size?: SegmentedControlSize }): React.ReactElement {
  const defaultProps = {
    children: (
      <>
        {children}
        <TabsPrimitive.Indicator
          className={INDICATOR_CLASS}
          data-slot="segmented-control-indicator"
        />
      </>
    ),
    className: cn(
      'relative z-0 flex w-fit items-center justify-center gap-0.5 rounded-lg bg-muted p-0.5',
      className,
    ),
    'data-slot': 'segmented-control',
  }
  const element = useRender({
    defaultTagName: DIV,
    props: mergeProps<typeof DIV>(defaultProps, props),
    render,
  })

  return <SegmentedControlContext.Provider value={size}>{element}</SegmentedControlContext.Provider>
}
