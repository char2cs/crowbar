import { Toast } from '@base-ui/react/toast'
import {
  CheckCircleIcon,
  CircleNotchIcon,
  InfoIcon,
  WarningCircleIcon,
  WarningIcon,
} from '@phosphor-icons/react'
import type React from 'react'
import type { AnchoredToastProviderProps } from '@/components/ui/anchored-toast-provider-props'
import { buttonVariants } from '@/components/ui/button-variants'
import { cn } from '@/lib/utils'

const DEFAULT_SIDE_OFFSET = 4

const TOAST_ICONS = {
  error: WarningCircleIcon,
  info: InfoIcon,
  loading: CircleNotchIcon,
  success: CheckCircleIcon,
  warning: WarningIcon,
} as const

const REPLAY_CLASS_NAMES = {
  error: { even: 'animate-toast-error-even', odd: 'animate-toast-error-odd' },
  success: { even: 'animate-toast-success-even', odd: 'animate-toast-success-odd' },
}

const ROOT_CLASS =
  'relative text-balance border bg-popover not-dark:bg-clip-padding text-popover-foreground text-xs transition-[scale,opacity] before:pointer-events-none before:absolute before:inset-0 before:shadow-[0_1px_--theme(--color-black/4%)] data-ending-style:scale-98 data-starting-style:scale-98 data-ending-style:opacity-0 data-starting-style:opacity-0 dark:before:shadow-[0_-1px_--theme(--color-white/6%)]'
const TOOLTIP_ROOT_CLASS = 'rounded-md shadow-md/5 before:rounded-[calc(var(--radius-md)-1px)]'
const STANDARD_ROOT_CLASS = 'rounded-lg shadow-lg/5 before:rounded-[calc(var(--radius-lg)-1px)]'
const ICON_CLASS =
  'in-data-[type=loading]:animate-spin in-data-[type=error]:text-destructive in-data-[type=info]:text-info in-data-[type=success]:text-success in-data-[type=warning]:text-warning in-data-[type=loading]:opacity-80'

type ToastData = {
  rootProps?: Omit<
    React.ComponentProps<typeof Toast.Root>,
    'children' | 'className' | 'swipeDirection' | 'toast'
  >
  tooltipStyle?: boolean
}

type ToastItem = ReturnType<typeof Toast.useToastManager>['toasts'][number]

function upsertReplayClassName(toast: { type?: string; updateKey?: number }) {
  const key = toast.updateKey ?? 0

  if (key <= 0) return undefined

  const family = toast.type === 'error' ? REPLAY_CLASS_NAMES.error : REPLAY_CLASS_NAMES.success

  return key % 2 === 0 ? family.even : family.odd
}

function ToastIcon({ type }: { type: string | undefined }) {
  const Icon = type ? TOAST_ICONS[type as keyof typeof TOAST_ICONS] : null

  if (!Icon) return null

  return (
    <div
      className="[&>svg]:h-lh [&>svg]:w-4 [&_svg]:pointer-events-none [&_svg]:shrink-0"
      data-slot="toast-icon"
      data-essential-motion=""
    >
      <Icon className={ICON_CLASS} />
    </div>
  )
}

function ToastAction({ toast }: { toast: ToastItem }) {
  if (!toast.actionProps) return null

  return (
    <div className="flex justify-end" data-slot="toast-action-row">
      <Toast.Action
        className={buttonVariants({ size: 'xs' })}
        data-slot="toast-action"
        onClick={toast.actionProps.onClick}
      >
        {toast.actionProps.children}
      </Toast.Action>
    </div>
  )
}

function StandardToastContent({ toast }: { toast: ToastItem }) {
  return (
    <Toast.Content className="pointer-events-auto flex flex-col gap-2 overflow-hidden px-3.5 py-3 text-sm">
      <div className="flex gap-2">
        <ToastIcon type={toast.type} />
        <div className="flex flex-col gap-0.5">
          <Toast.Title
            className="min-w-0 break-words font-medium"
            data-slot="toast-title"
            data-selectable
          />
          <Toast.Description
            className="min-w-0 break-words text-muted-foreground"
            data-slot="toast-description"
            data-selectable
          />
        </div>
      </div>
      <ToastAction toast={toast} />
    </Toast.Content>
  )
}

function TooltipToastContent() {
  return (
    <Toast.Content className="pointer-events-auto px-2 py-1">
      <Toast.Title data-slot="toast-title" />
    </Toast.Content>
  )
}

function AnchoredToast({ toast }: { toast: ToastItem }) {
  const toastData = toast.data as ToastData | undefined
  const tooltipStyle = toastData?.tooltipStyle ?? false
  const positionerProps = toast.positionerProps
  const rootClassName = cn(
    ROOT_CLASS,
    tooltipStyle ? TOOLTIP_ROOT_CLASS : STANDARD_ROOT_CLASS,
    upsertReplayClassName(toast),
  )

  if (!positionerProps?.anchor) return null

  return (
    <Toast.Positioner
      className="z-50 max-w-[min(--spacing(64),var(--available-width))]"
      data-slot="toast-positioner"
      sideOffset={positionerProps.sideOffset ?? DEFAULT_SIDE_OFFSET}
      toast={toast}
    >
      <Toast.Root
        className={rootClassName}
        {...toastData?.rootProps}
        data-slot="toast-popup"
        toast={toast}
      >
        {tooltipStyle ? <TooltipToastContent /> : <StandardToastContent toast={toast} />}
      </Toast.Root>
    </Toast.Positioner>
  )
}

function AnchoredToasts({
  portalProps,
}: {
  portalProps?: React.ComponentProps<typeof Toast.Portal>
}): React.ReactElement {
  const { toasts } = Toast.useToastManager()

  return (
    <Toast.Portal data-slot="toast-portal-anchored" {...portalProps}>
      <Toast.Viewport className="outline-none" data-slot="toast-viewport-anchored">
        {toasts.map((toast) => (
          <AnchoredToast key={toast.id} toast={toast} />
        ))}
      </Toast.Viewport>
    </Toast.Portal>
  )
}

const anchoredToastManager: ReturnType<typeof Toast.createToastManager> = Toast.createToastManager()

export function AnchoredToastProvider({
  children,
  portalProps,
  ...props
}: AnchoredToastProviderProps): React.ReactElement {
  return (
    <Toast.Provider toastManager={anchoredToastManager} {...props}>
      {children}
      <AnchoredToasts portalProps={portalProps} />
    </Toast.Provider>
  )
}
