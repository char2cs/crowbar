'use client'

import type * as React from 'react'

import { Popover } from '@base-ui/react/popover'

type EmojiPopoverProps = {
  children: React.ReactNode
  control: React.ReactNode
  isOpen: boolean
  setIsOpen: React.Dispatch<boolean>
}

export function EmojiPopover({ children, control, isOpen, setIsOpen }: EmojiPopoverProps) {
  return (
    <Popover.Root open={isOpen} onOpenChange={setIsOpen}>
      <Popover.Trigger render={control as React.ReactElement} />

      <Popover.Portal>
        <Popover.Positioner className="z-100">
          <Popover.Popup>{children}</Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}
