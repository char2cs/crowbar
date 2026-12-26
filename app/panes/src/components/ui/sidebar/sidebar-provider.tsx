'use client'

import * as React from 'react'
import { SidebarContext } from '@/components/ui/sidebar/sidebar-context'
import type { SidebarContextProps } from '@/components/ui/sidebar/sidebar-context-props'
import { cn } from '@/lib/styling/class-names'

const SIDEBAR_WIDTH: string = '16rem'
const SIDEBAR_WIDTH_ICON: string = '3rem'
const SIDEBAR_KEYBOARD_SHORTCUT: string = 'b'

type SidebarProviderProps = React.ComponentProps<'div'> & {
  defaultOpen?: boolean
  open?: boolean
  onOpenChange?: React.Dispatch<boolean>
}

function isToggleShortcut(event: KeyboardEvent) {
  const hasModifier = event.metaKey || event.ctrlKey

  return !event.defaultPrevented && event.key === SIDEBAR_KEYBOARD_SHORTCUT && hasModifier
}

function listenForToggleShortcut(toggle: VoidFunction) {
  const handleKeyDown = (event: KeyboardEvent): void => {
    if (!isToggleShortcut(event)) return
    event.preventDefault()
    toggle()
  }

  window.addEventListener('keydown', handleKeyDown)

  return () => window.removeEventListener('keydown', handleKeyDown)
}

function useSidebarState({
  defaultOpen = true,
  onOpenChange,
  open: openProp,
}: SidebarProviderProps) {
  const [uncontrolledOpen, setUncontrolledOpen] = React.useState(defaultOpen)
  const open = openProp ?? uncontrolledOpen
  const commit = onOpenChange ?? setUncontrolledOpen
  const setOpen = React.useCallback(
    (value: React.SetStateAction<boolean>) =>
      commit(typeof value === 'function' ? value(open) : value),
    [commit, open],
  )
  const toggleSidebar = React.useCallback(() => setOpen((current) => !current), [setOpen])

  React.useEffect(() => listenForToggleShortcut(toggleSidebar), [toggleSidebar])

  const state = open ? 'expanded' : 'collapsed'

  return React.useMemo<SidebarContextProps>(
    () => ({ open, setOpen, state, toggleSidebar }),
    [state, open, setOpen, toggleSidebar],
  )
}

const WIDTHS = { '--sidebar-width': SIDEBAR_WIDTH, '--sidebar-width-icon': SIDEBAR_WIDTH_ICON }

export function SidebarProvider(props: SidebarProviderProps): React.ReactElement {
  const {
    children,
    className,
    defaultOpen: _defaultOpen,
    onOpenChange: _onOpenChange,
    open: _open,
    style,
    ...rest
  } = props
  const contextValue = useSidebarState(props)

  return (
    <SidebarContext.Provider value={contextValue}>
      <div
        className={cn(
          'group/sidebar-wrapper flex min-h-svh w-full has-data-[variant=inset]:bg-sidebar',
          className,
        )}
        data-slot="sidebar-wrapper"
        style={{ ...WIDTHS, ...style } as React.CSSProperties}
        {...rest}
      >
        {children}
      </div>
    </SidebarContext.Provider>
  )
}
