'use client'

import type * as React from 'react'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

const TONE_CLASS_NAMES = { neutral: undefined, error: 'text-destructive', success: 'text-success' }

type Tone = keyof typeof TONE_CLASS_NAMES

type SidebarEmptyActionStateProps = React.ComponentProps<'div'> & {
  icon?: React.ReactNode
  message: React.ReactNode
  description?: React.ReactNode
  actionLabel?: React.ReactNode
  onAction?: VoidFunction
  actionDisabled?: boolean
  actionClassName?: string
  tone?: Tone
}

type EmptyStateActionProps = Pick<
  SidebarEmptyActionStateProps,
  'actionClassName' | 'actionDisabled' | 'actionLabel' | 'onAction'
>

function EmptyStateAction({
  actionClassName,
  actionDisabled,
  actionLabel,
  onAction,
}: EmptyStateActionProps) {
  if (!actionLabel || !onAction) return null

  return (
    <Button
      type="button"
      variant="ghost"
      compact
      className={cn(
        'ui-text-xs h-6 px-2 text-muted-foreground hover:text-foreground',
        actionClassName,
      )}
      disabled={actionDisabled}
      onClick={onAction}
    >
      {actionLabel}
    </Button>
  )
}

export function SidebarEmptyActionState({
  icon,
  message,
  description,
  actionLabel,
  onAction,
  actionDisabled = false,
  className,
  actionClassName,
  tone = 'neutral',
  children,
  ...props
}: SidebarEmptyActionStateProps): React.ReactElement {
  const toneClass = TONE_CLASS_NAMES[tone]
  const rootClass =
    'ui-font flex min-h-24 select-none flex-col items-center justify-center gap-1.5 px-3 py-6 text-center text-muted-foreground'
  const iconClass = 'mb-0.5 flex size-7 items-center justify-center text-muted-foreground'

  return (
    <div className={cn(rootClass, className)} {...props}>
      {icon ? <span className={cn(iconClass, toneClass)}>{icon}</span> : null}
      <div className={cn('ui-text-sm leading-[1.35]', toneClass)}>{message}</div>
      {description ? (
        <div className="ui-text-xs max-w-[24ch] leading-[1.35] text-muted-foreground">
          {description}
        </div>
      ) : null}
      <EmptyStateAction
        actionClassName={actionClassName}
        actionDisabled={actionDisabled}
        actionLabel={actionLabel}
        onAction={onAction}
      />
      {children}
    </div>
  )
}
