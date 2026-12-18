'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import { XIcon } from '@phosphor-icons/react'
import type React from 'react'
import { Button } from '@/components/ui/button/button'
import { DialogPortal } from '@/components/ui/dialog/dialog'
import { DialogBackdrop } from '@/components/ui/primitive-dialog/dialog-backdrop'
import { DialogViewport } from '@/components/ui/primitive-dialog/dialog-viewport'
import { cn } from '@/lib/styling/class-names'

const POPUP_CLASS =
  'relative row-start-2 flex max-h-full min-h-0 w-full min-w-0 max-w-lg origin-center flex-col rounded-2xl border bg-popover not-dark:bg-clip-padding text-popover-foreground opacity-[calc(1-var(--nested-dialogs))] shadow-lg/5 outline-none transition-[opacity,translate] duration-200 ease-in-out will-change-transform before:pointer-events-none before:absolute before:inset-0 before:rounded-[calc(var(--radius-2xl)-1px)] before:shadow-[0_1px_--theme(--color-black/4%)] data-ending-style:opacity-0 data-starting-style:opacity-0 dark:before:shadow-[0_-1px_--theme(--color-white/6%)]'
const MOBILE_POPUP_CLASS =
  'max-sm:max-w-none max-sm:origin-bottom max-sm:rounded-none max-sm:border-x-0 max-sm:border-t max-sm:border-b-0 max-sm:data-ending-style:translate-y-4 max-sm:data-starting-style:translate-y-4 max-sm:before:hidden max-sm:before:rounded-none'
const MOBILE_VIEWPORT_CLASS = 'max-sm:grid-rows-[1fr_auto] max-sm:p-0 max-sm:pt-12'

type DialogContentProps = DialogPrimitive.Popup.Props & {
  showCloseButton?: boolean
  bottomStickOnMobile?: boolean
  closeProps?: DialogPrimitive.Close.Props
  portalProps?: DialogPrimitive.Portal.Props
}

function DialogCloseButton(props: DialogPrimitive.Close.Props) {
  return (
    <DialogPrimitive.Close
      aria-label="Close"
      className="absolute end-2 top-2"
      render={<Button size="icon" variant="ghost" />}
      {...props}
    >
      <XIcon />
    </DialogPrimitive.Close>
  )
}

export function DialogContent({
  className,
  children,
  showCloseButton = true,
  bottomStickOnMobile = true,
  closeProps,
  portalProps,
  ...props
}: DialogContentProps): React.ReactElement {
  const viewportClassName = cn(bottomStickOnMobile && MOBILE_VIEWPORT_CLASS)
  const popupClassName = cn(POPUP_CLASS, bottomStickOnMobile && MOBILE_POPUP_CLASS, className)

  return (
    <DialogPortal {...portalProps}>
      <DialogBackdrop />
      <DialogViewport className={viewportClassName}>
        <DialogPrimitive.Popup className={popupClassName} data-slot="dialog-popup" {...props}>
          {children}
          {showCloseButton && <DialogCloseButton {...closeProps} />}
        </DialogPrimitive.Popup>
      </DialogViewport>
    </DialogPortal>
  )
}
