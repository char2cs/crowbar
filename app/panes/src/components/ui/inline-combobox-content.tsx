'use client'

import type * as React from 'react'

import { ComboboxPopover, Portal, useComboboxContext } from '@ariakit/react'

import { cn } from '@/lib/styling/class-names'

type ComboboxStore = NonNullable<ReturnType<typeof useComboboxContext>>

function wrapActiveItem(store: ComboboxStore, event: React.KeyboardEvent<HTMLDivElement>) {
  const { items, activeId } = store.getState()
  if (!items.length) return

  const currentIndex = items.findIndex((item) => item.id === activeId)
  const wrapsUp = event.key === 'ArrowUp' && currentIndex <= 0
  const wrapsDown = event.key === 'ArrowDown' && currentIndex >= items.length - 1
  if (!wrapsUp && !wrapsDown) return

  event.preventDefault()
  store.setActiveId(wrapsUp ? store.last() : store.first())
}

export const InlineComboboxContent: typeof ComboboxPopover = ({ className, ...props }) => {
  const store = useComboboxContext()

  return (
    <Portal>
      <ComboboxPopover
        className={cn(
          'z-500 max-h-[288px] w-[300px] overflow-y-auto rounded-md border border-border bg-popover text-popover-foreground shadow-md',
          className,
        )}
        onKeyDownCapture={(event) => store && wrapActiveItem(store, event)}
        {...props}
      />
    </Portal>
  )
}
