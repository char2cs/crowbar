'use client'

import { Dialog as DialogPrimitive } from '@base-ui/react/dialog'
import { XIcon } from '@phosphor-icons/react'
import type React from 'react'
import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { Dialog, DialogPortal } from '@/components/ui/dialog/dialog'
import { DialogBackdrop } from '@/components/ui/primitive-dialog/dialog-backdrop'
import { DialogViewport } from '@/components/ui/primitive-dialog/dialog-viewport'
import { cn } from '@/lib/styling/class-names'

const MEDIUM = 'md'
const ICON_SIZE = 16

const SIZE_CLASS_NAMES = {
  sm: 'sm:max-w-sm',
  [MEDIUM]: 'sm:max-w-md',
  lg: 'sm:max-w-2xl',
  xl: 'sm:max-w-4xl',
}

const POPUP_CLASS =
  'relative row-start-2 flex w-full flex-col rounded-xl bg-popover text-popover-foreground shadow-lg/5 outline-none overflow-hidden transition-[opacity,translate] duration-200 ease-in-out data-ending-style:opacity-0 data-starting-style:opacity-0 max-w-[calc(100%-2rem)]'

type AppDialogIconComponent = React.ComponentType<{ size?: number; className?: string }>

type AppDialogClassNames = {
  content?: string
  modal?: string
  header?: string
  title?: string
  headerActions?: string
}

interface AppDialogProps {
  children?: React.ReactNode
  title?: React.ReactNode
  icon?: AppDialogIconComponent
  headerActions?: React.ReactNode
  onClose?: VoidFunction
  footer?: React.ReactNode
  size?: keyof typeof SIZE_CLASS_NAMES
  classNames?: AppDialogClassNames
  className?: string
}

type AppDialogHeaderProps = Pick<
  AppDialogProps,
  'classNames' | 'headerActions' | 'onClose' | 'title'
> & {
  Icon: AppDialogIconComponent | undefined
}

function AppDialogHeader({
  Icon,
  classNames,
  headerActions,
  onClose,
  title,
}: AppDialogHeaderProps) {
  const hasHeaderContent = Boolean(title || Icon || headerActions)

  if (!hasHeaderContent) return null

  return (
    <div className={cn('shrink-0 flex items-center gap-2 border-b px-4 py-3', classNames?.header)}>
      {Icon && <Icon size={ICON_SIZE} className="shrink-0 text-muted-foreground" />}
      {title && (
        <DialogPrimitive.Title
          className={cn('font-heading font-normal text-sm leading-none', classNames?.title)}
        >
          {title}
        </DialogPrimitive.Title>
      )}
      {headerActions && (
        <div className={cn('ml-2 flex items-center gap-2', classNames?.headerActions)}>
          {headerActions}
        </div>
      )}
      <DialogPrimitive.Close
        data-slot="dialog-close"
        render={<Button variant="ghost" className="ml-auto shrink-0" size="icon-sm" />}
        onClick={onClose}
      >
        <XIcon />
        <span className="sr-only">Close</span>
      </DialogPrimitive.Close>
    </div>
  )
}

function AppDialogFooter({ footer }: Pick<AppDialogProps, 'footer'>) {
  if (!footer) return null

  return (
    <div className="shrink-0 flex flex-row justify-end gap-2 border-t bg-muted/50 px-4 py-3 rounded-b-xl">
      {footer}
    </div>
  )
}

export function AppDialog({
  children,
  title,
  icon,
  headerActions,
  onClose,
  footer,
  size = MEDIUM,
  classNames,
  className,
}: AppDialogProps): React.ReactElement {
  const [open, setOpen] = useState(true)
  const handleOpenChange: DialogPrimitive.Root.Props['onOpenChange'] = (nextOpen) => {
    setOpen(nextOpen)
    if (!nextOpen) onClose?.()
  }
  const sizeClassName = !classNames?.modal && (SIZE_CLASS_NAMES[size] ?? SIZE_CLASS_NAMES[MEDIUM])

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogPortal>
        <DialogBackdrop />
        <DialogViewport>
          <DialogPrimitive.Popup
            data-slot="dialog-content"
            className={cn(POPUP_CLASS, sizeClassName, className, classNames?.modal)}
          >
            <AppDialogHeader
              Icon={icon}
              classNames={classNames}
              headerActions={headerActions}
              onClose={onClose}
              title={title}
            />
            <div className={cn('flex-1 min-h-0', classNames?.content ?? 'overflow-auto p-4')}>
              {children}
            </div>
            <AppDialogFooter footer={footer} />
          </DialogPrimitive.Popup>
        </DialogViewport>
      </DialogPortal>
    </Dialog>
  )
}
