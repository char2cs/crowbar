import * as React from 'react'
import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { ContextMenu as ContextMenuPrimitive } from '@base-ui/react/context-menu'
import { Menu as MenuPrimitive } from '@base-ui/react/menu'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'
import { hasNativeMenu, showNativeMenu } from '@/components/ui/context-menu/native-menu'

interface ContextMenuRootProps {
  isOpen: boolean
  position: { x: number; y: number }
  items: ContextMenuItem[]
  onClose: VoidFunction
  className?: string
  footer?: React.ReactNode
}

const menuItemClass =
  "flex min-h-8 cursor-default select-none items-center gap-2 rounded-sm px-2 py-1 text-base text-foreground outline-none data-disabled:pointer-events-none data-highlighted:bg-accent data-highlighted:text-accent-foreground data-disabled:opacity-64 sm:min-h-7 sm:text-sm [&>svg:not([class*='opacity-'])]:opacity-80 [&>svg:not([class*='size-'])]:size-4.5 sm:[&>svg:not([class*='size-'])]:size-4 [&>svg]:pointer-events-none [&>svg]:-mx-0.5 [&>svg]:shrink-0"

const popupClass =
  "relative flex not-[class*='w-']:min-w-[180px] origin-(--transform-origin) rounded-lg border bg-popover not-dark:bg-clip-padding shadow-lg/5 outline-none before:pointer-events-none before:absolute before:inset-0 before:rounded-[calc(var(--radius-lg)-1px)] before:shadow-[0_1px_--theme(--color-black/4%)] focus:outline-none dark:before:shadow-[0_-1px_--theme(--color-white/6%)]"

const SUBMENU_OFFSET = -4
const MENU_Z_INDEX_CLASS = 'z-[10040]'
const MENU_BODY_CLASS = 'max-h-(--available-height) w-full overflow-y-auto p-1'

type CloseRef = React.RefObject<VoidFunction>

type MenuEntryProps = { item: ContextMenuItem; onCloseRef: CloseRef }

function MenuEntries({ items, onCloseRef }: { items: ContextMenuItem[]; onCloseRef: CloseRef }) {
  return items.map((item) => <MenuEntry key={item.id} item={item} onCloseRef={onCloseRef} />)
}

function SubmenuEntry({ item, onCloseRef }: MenuEntryProps) {
  return (
    <MenuPrimitive.SubmenuRoot>
      <MenuPrimitive.SubmenuTrigger
        disabled={item.disabled}
        className={cn(menuItemClass, item.className)}
      >
        <span className="flex-1">{item.label}</span>
        <CaretRightIcon className="ml-auto size-4 opacity-60" />
      </MenuPrimitive.SubmenuTrigger>
      <MenuPrimitive.Portal>
        <MenuPrimitive.Positioner
          side="right"
          align="start"
          sideOffset={SUBMENU_OFFSET}
          className={MENU_Z_INDEX_CLASS}
        >
          <MenuPrimitive.Popup className={popupClass}>
            <div className={MENU_BODY_CLASS}>
              <MenuEntries items={item.items ?? []} onCloseRef={onCloseRef} />
            </div>
          </MenuPrimitive.Popup>
        </MenuPrimitive.Positioner>
      </MenuPrimitive.Portal>
    </MenuPrimitive.SubmenuRoot>
  )
}

function ActionEntry({ item, onCloseRef }: MenuEntryProps) {
  const handleClick = () => {
    item.onClick()
    if (item.closeOnClick !== false) onCloseRef.current()
  }

  return (
    <MenuPrimitive.Item
      disabled={item.disabled}
      className={cn(menuItemClass, item.className)}
      onClick={handleClick}
    >
      {item.icon}
      <span className="flex-1">{item.label}</span>
      {item.shortcut && (
        <kbd className="ms-auto font-medium font-sans text-muted-foreground/72 text-xs tracking-widest">
          {item.shortcut}
        </kbd>
      )}
    </MenuPrimitive.Item>
  )
}

function MenuEntry({ item, onCloseRef }: MenuEntryProps) {
  if (item.separator) {
    return <MenuPrimitive.Separator className="mx-2 my-1 h-px bg-border" />
  }

  if (item.items && item.items.length > 0)
    return <SubmenuEntry item={item} onCloseRef={onCloseRef} />

  return <ActionEntry item={item} onCloseRef={onCloseRef} />
}

function useLatestCloseRef(onClose: VoidFunction) {
  const onCloseRef = useRef(onClose)

  useEffect(() => {
    onCloseRef.current = onClose
  }, [onClose])

  return onCloseRef
}

function pointAnchor(position: { x: number; y: number }) {
  const { x, y } = position
  const rect = { x, y, top: y, left: x, right: x, bottom: y, width: 0, height: 0 }

  return { getBoundingClientRect: () => ({ ...rect, toJSON: () => rect }) as DOMRect }
}

function ImperativeContextMenu({
  isOpen,
  position,
  items,
  onClose,
  className,
  footer,
}: ContextMenuRootProps) {
  const onCloseRef = useLatestCloseRef(onClose)
  const virtualAnchor = useMemo(
    () => pointAnchor({ x: position.x, y: position.y }),
    [position.x, position.y],
  )
  const handleOpenChange: ContextMenuPrimitive.Root.Props['onOpenChange'] = (open) =>
    !open && onCloseRef.current()

  return (
    <ContextMenuPrimitive.Root open={isOpen} onOpenChange={handleOpenChange}>
      <MenuPrimitive.Portal>
        <MenuPrimitive.Positioner
          anchor={virtualAnchor}
          side="bottom"
          align="start"
          sideOffset={0}
          className={MENU_Z_INDEX_CLASS}
        >
          <MenuPrimitive.Popup className={cn(popupClass, className)}>
            <div className={MENU_BODY_CLASS}>
              <MenuEntries items={items} onCloseRef={onCloseRef} />
              {footer}
            </div>
          </MenuPrimitive.Popup>
        </MenuPrimitive.Positioner>
      </MenuPrimitive.Portal>
    </ContextMenuPrimitive.Root>
  )
}

interface ContextMenuState<T = unknown> {
  isOpen: boolean
  position: { x: number; y: number }
  data: T | null
}

export function useContextMenu<T = unknown>() {
  const [state, setState] = useState<ContextMenuState<T>>({
    isOpen: false,
    position: { x: 0, y: 0 },
    data: null,
  })

  const open = useCallback((e: React.MouseEvent, data?: T) => {
    e.preventDefault()
    e.stopPropagation()
    setState({ isOpen: true, position: { x: e.clientX, y: e.clientY }, data: data ?? null })
  }, [])

  const openAt = useCallback((position: { x: number; y: number }, data?: T) => {
    setState({ isOpen: true, position, data: data ?? null })
  }, [])

  const close = useCallback(() => {
    setState((s) => ({ ...s, isOpen: false }))
  }, [])

  return { ...state, open, openAt, close }
}

type NativeMenuRequest = {
  items: ContextMenuItem[]
  position: { x: number; y: number }
  onClose: VoidFunction
  onFailure: VoidFunction
}

type NativeMenuSession = { cancelled: boolean }

async function runNativeMenu(request: NativeMenuRequest, session: NativeMenuSession) {
  try {
    await showNativeMenu(request.items, request.position, () => session.cancelled)
    if (!session.cancelled) request.onClose()
  } catch (error) {
    console.error('Failed to show native context menu:', error)
    if (!session.cancelled) request.onFailure()
  }
}

function cancelSession(session: NativeMenuSession) {
  session.cancelled = true
}

function useNativeContextMenu(props: ContextMenuRootProps, onCloseRef: CloseRef) {
  const { isOpen, items, position } = props
  const [nativeFailed, setNativeFailed] = useState(false)
  const latest = useRef({ items, position })

  useEffect(() => {
    latest.current = { items, position }
  })

  useEffect(() => {
    if (!hasNativeMenu() || !isOpen) return
    const session = { cancelled: false }
    const onClose = () => onCloseRef.current()
    const onFailure = () => setNativeFailed(true)
    setNativeFailed(false)
    void runNativeMenu({ ...latest.current, onClose, onFailure }, session)
    return () => cancelSession(session)
  }, [isOpen, onCloseRef])

  return hasNativeMenu() && !nativeFailed
}

function ContextMenuHost(props: ContextMenuRootProps) {
  const onCloseRef = useLatestCloseRef(props.onClose)
  const isNativeShown = useNativeContextMenu(props, onCloseRef)

  if (isNativeShown) return null

  return <ImperativeContextMenu {...props} />
}

export { ContextMenuHost as ContextMenu }
