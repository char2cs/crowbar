'use client'

import * as React from 'react'

import { Popover as PopoverPrimitive } from '@base-ui/react/popover'

import { TableToolbarAnchor } from './table-toolbar-anchor'

export function TableToolbarPopoverContent({ children }: { children: React.ReactElement }) {
  const anchor = React.useContext(TableToolbarAnchor)

  return (
    <PopoverPrimitive.Portal>
      <PopoverPrimitive.Positioner anchor={anchor} className="z-50">
        <PopoverPrimitive.Popup
          className="outline-none"
          initialFocus={false}
          finalFocus={false}
          render={children}
        />
      </PopoverPrimitive.Positioner>
    </PopoverPrimitive.Portal>
  )
}
