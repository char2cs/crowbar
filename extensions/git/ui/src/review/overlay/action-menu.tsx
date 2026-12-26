import { useCallback, useRef, useState, type ReactNode, type RefObject } from 'react'
import { createPortal } from 'react-dom'
import { classNames } from '@/review/control/class-names'
import { menuPlaceAt, type MenuPlace } from './menu-place'
import { useDismiss } from './use-dismiss'

interface MenuItem {
  label: string
  icon: ReactNode
  onSelect(): void
  destructive?: boolean
  separated?: boolean
}

interface ActionMenuProps {
  label: string
  icon: ReactNode
  items: readonly MenuItem[]
}

interface MenuListProps {
  listRef: RefObject<HTMLDivElement | null>
  place: MenuPlace
  items: readonly MenuItem[]
  onSelect(item: MenuItem): void
}

function MenuList({ listRef, place, items, onSelect }: MenuListProps) {
  return createPortal(
    <div ref={listRef} role="menu" className="rv-menu" style={place.style}>
      {items.map((item) => (
        <div key={item.label}>
          {item.separated && <hr className="rv-menu-separator" />}
          <button
            type="button"
            role="menuitem"
            className={classNames('rv-menu-item', item.destructive && 'rv-menu-item-danger')}
            onClick={() => onSelect(item)}
          >
            {item.icon}
            {item.label}
          </button>
        </div>
      ))}
    </div>,
    place.host,
  )
}

export function ActionMenu({ label, icon, items }: ActionMenuProps) {
  const [place, setPlace] = useState<MenuPlace | null>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const close = useCallback(() => setPlace(null), [])
  useDismiss(triggerRef, { active: place !== null, onDismiss: close, floatingRef: listRef })

  const select = (item: MenuItem) => {
    close()
    item.onSelect()
  }

  return (
    <span className="rv-menu-root">
      <button
        ref={triggerRef}
        type="button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={place !== null}
        className="rv-menu-trigger"
        onClick={(event) => setPlace(place ? null : menuPlaceAt(event.currentTarget))}
      >
        {icon}
      </button>
      {place && <MenuList listRef={listRef} place={place} items={items} onSelect={select} />}
    </span>
  )
}
