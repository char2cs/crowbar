'use client'

import { Select as SelectPrimitive } from '@base-ui/react/select'
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react'
import type * as React from 'react'
import { cn } from '@/lib/styling/class-names'

export const Select: typeof SelectPrimitive.Root = SelectPrimitive.Root

const DEFAULT_SIDE_OFFSET = 4

const SCROLL_ARROW_BASE =
  'z-50 flex h-6 w-full cursor-default items-center justify-center before:pointer-events-none before:absolute before:h-[200%] before:from-50% before:from-popover'
const SCROLL_UP_CLASS = `top-0 ${SCROLL_ARROW_BASE} before:inset-x-px before:top-px before:rounded-t-[calc(var(--radius-lg)-1px)] before:bg-linear-to-b`
const SCROLL_DOWN_CLASS = `bottom-0 ${SCROLL_ARROW_BASE} before:inset-x-px before:bottom-px before:rounded-b-[calc(var(--radius-lg)-1px)] before:bg-linear-to-t`
const LIST_FRAME_CLASS =
  'relative h-full min-w-(--anchor-width) rounded-lg border bg-popover not-dark:bg-clip-padding shadow-lg/5 before:pointer-events-none before:absolute before:inset-0 before:rounded-[calc(var(--radius-lg)-1px)] before:shadow-[0_1px_--theme(--color-black/4%)] dark:before:shadow-[0_-1px_--theme(--color-white/6%)]'

type SelectPopupProps = SelectPrimitive.Popup.Props & {
  portalProps?: SelectPrimitive.Portal.Props
  side?: SelectPrimitive.Positioner.Props['side']
  sideOffset?: SelectPrimitive.Positioner.Props['sideOffset']
  align?: SelectPrimitive.Positioner.Props['align']
  alignOffset?: SelectPrimitive.Positioner.Props['alignOffset']
  alignItemWithTrigger?: SelectPrimitive.Positioner.Props['alignItemWithTrigger']
  anchor?: SelectPrimitive.Positioner.Props['anchor']
}

function SelectPopupBody({ children, className, ...props }: SelectPrimitive.Popup.Props) {
  return (
    <SelectPrimitive.Popup
      className="origin-(--transform-origin) text-foreground outline-none"
      data-slot="select-popup"
      {...props}
    >
      <SelectPrimitive.ScrollUpArrow className={SCROLL_UP_CLASS} data-slot="select-scroll-up-arrow">
        <CaretUpIcon className="relative size-4.5 sm:size-4" />
      </SelectPrimitive.ScrollUpArrow>
      <div className={LIST_FRAME_CLASS}>
        <SelectPrimitive.List
          className={cn('max-h-(--available-height) overflow-y-auto p-1', className)}
          data-slot="select-list"
        >
          {children}
        </SelectPrimitive.List>
      </div>
      <SelectPrimitive.ScrollDownArrow
        className={SCROLL_DOWN_CLASS}
        data-slot="select-scroll-down-arrow"
      >
        <CaretDownIcon className="relative size-4.5 sm:size-4" />
      </SelectPrimitive.ScrollDownArrow>
    </SelectPrimitive.Popup>
  )
}

function SelectPopup({
  side = 'bottom',
  sideOffset = DEFAULT_SIDE_OFFSET,
  align = 'start',
  alignOffset = 0,
  alignItemWithTrigger = true,
  anchor,
  portalProps,
  ...props
}: SelectPopupProps): React.ReactElement {
  return (
    <SelectPrimitive.Portal {...portalProps}>
      <SelectPrimitive.Positioner
        align={align}
        alignItemWithTrigger={alignItemWithTrigger}
        alignOffset={alignOffset}
        anchor={anchor}
        className="z-50 select-none"
        data-slot="select-positioner"
        side={side}
        sideOffset={sideOffset}
      >
        <SelectPopupBody {...props} />
      </SelectPrimitive.Positioner>
    </SelectPrimitive.Portal>
  )
}

export { SelectPopup as SelectContent }
