import { Toast } from '@base-ui/react/toast'
import {
  CheckCircleIcon,
  CircleNotchIcon,
  InfoIcon,
  WarningCircleIcon,
  WarningIcon,
  XIcon,
} from '@phosphor-icons/react'
import { buttonVariants } from '@/components/ui/button/button-variants'
import { toastManager } from '@/lib/interaction/toast-manager'

const TOAST_ICONS = {
  error: WarningCircleIcon,
  info: InfoIcon,
  loading: CircleNotchIcon,
  success: CheckCircleIcon,
  warning: WarningIcon,
} as const

const SIDE = { left: 'left', right: 'right', down: 'down' } as const

type SwipeDirection = (typeof SIDE)[keyof typeof SIDE]

type SidebarSide = typeof SIDE.left | typeof SIDE.right

const SWIPE_DIRECTIONS: Record<SidebarSide, SwipeDirection[]> = {
  left: [SIDE.left, SIDE.down],
  right: [SIDE.right, SIDE.down],
}

const FLOATING_SIDE_CLASS: Record<SidebarSide, string> = {
  left: 'left-4',
  right: 'right-4',
}

interface SidebarToastOverlayProps {
  sidebarOpen: boolean
  sidebarSide: SidebarSide
}

type SidebarToast = ReturnType<typeof Toast.useToastManager>['toasts'][number]

const SIDEBAR_TOAST_LIMIT = 3

function isPinned(toast: SidebarToast): boolean {
  return toast.timeout === 0
}

function selectVisibleToasts(toasts: SidebarToast[]): SidebarToast[] {
  const pinnedCount = toasts.filter(isPinned).length
  const transientSlots = Math.max(0, SIDEBAR_TOAST_LIMIT - pinnedCount)
  const shownTransient = new Set(
    toasts.filter((toast) => !isPinned(toast)).slice(0, transientSlots),
  )
  return toasts.filter((toast) => isPinned(toast) || shownTransient.has(toast))
}

function ToastBody({ toast }: { toast: SidebarToast }) {
  const Icon = toast.type ? TOAST_ICONS[toast.type as keyof typeof TOAST_ICONS] : null

  return (
    <div className="flex min-w-0 gap-2 pr-6">
      {Icon && (
        <div
          className="[&>svg]:h-lh [&>svg]:w-4 [&_svg]:pointer-events-none [&_svg]:shrink-0"
          data-slot="toast-icon"
          data-essential-motion=""
        >
          <Icon className="in-data-[type=loading]:animate-spin in-data-[type=error]:text-destructive in-data-[type=info]:text-info in-data-[type=success]:text-success in-data-[type=warning]:text-warning in-data-[type=loading]:opacity-80" />
        </div>
      )}
      <div className="flex min-w-0 flex-col gap-0.5">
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
  )
}

function ToastActionRow({ action }: { action: NonNullable<SidebarToast['actionProps']> }) {
  return (
    <div className="flex justify-end" data-slot="toast-action-row">
      <Toast.Action
        className={buttonVariants({ size: 'xs' })}
        data-slot="toast-action"
        onClick={action.onClick}
      >
        {action.children}
      </Toast.Action>
    </div>
  )
}

function SidebarToastItem({
  toast,
  swipeDirection,
}: {
  toast: SidebarToast
  swipeDirection: SwipeDirection[]
}) {
  return (
    <Toast.Root
      toast={toast}
      swipeDirection={swipeDirection}
      className="pointer-events-auto relative w-full overflow-hidden rounded-lg border bg-popover px-3.5 py-3 text-sm text-popover-foreground shadow-lg/5 not-dark:bg-clip-padding transition-opacity duration-200 data-starting-style:opacity-0 data-ending-style:opacity-0"
    >
      <Toast.Content className="flex min-w-0 flex-col gap-2">
        <ToastBody toast={toast} />
        {toast.actionProps && <ToastActionRow action={toast.actionProps} />}
      </Toast.Content>
      <Toast.Close className="absolute top-3 right-3 rounded p-0.5 opacity-50 hover:opacity-100 hover:bg-muted transition-opacity">
        <XIcon className="h-3.5 w-3.5" />
      </Toast.Close>
    </Toast.Root>
  )
}

function ToastList({
  toasts,
  swipeDirection,
}: {
  toasts: SidebarToast[]
  swipeDirection: SwipeDirection[]
}) {
  return toasts.map((toast) => (
    <SidebarToastItem key={toast.id} toast={toast} swipeDirection={swipeDirection} />
  ))
}

function SidebarToastOverlayInner({ sidebarOpen, sidebarSide }: SidebarToastOverlayProps) {
  const { toasts } = Toast.useToastManager()
  const swipeDirection = SWIPE_DIRECTIONS[sidebarSide]

  if (sidebarOpen) {
    return (
      <Toast.Viewport
        className="pointer-events-none absolute inset-x-0 bottom-0 z-50 flex w-full flex-col-reverse gap-2 p-2"
        data-slot="sidebar-toast-viewport"
      >
        <ToastList toasts={selectVisibleToasts(toasts)} swipeDirection={swipeDirection} />
      </Toast.Viewport>
    )
  }

  return (
    <Toast.Portal>
      <Toast.Viewport
        className={`fixed bottom-4 z-60 flex w-72 flex-col gap-2 ${FLOATING_SIDE_CLASS[sidebarSide]}`}
        data-slot="sidebar-toast-viewport-fallback"
      >
        <ToastList toasts={toasts} swipeDirection={swipeDirection} />
      </Toast.Viewport>
    </Toast.Portal>
  )
}

export function SidebarToastOverlay({ sidebarOpen, sidebarSide }: SidebarToastOverlayProps) {
  return (
    <Toast.Provider toastManager={toastManager}>
      <SidebarToastOverlayInner sidebarOpen={sidebarOpen} sidebarSide={sidebarSide} />
    </Toast.Provider>
  )
}
