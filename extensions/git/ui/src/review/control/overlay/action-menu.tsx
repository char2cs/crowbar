import { useCallback, useRef, useState, type ReactNode } from 'react'
import { classNames } from '@/review/control/basic/class-names'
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
  items: readonly MenuItem[]
  onSelect(item: MenuItem): void
}

function MenuList({ items, onSelect }: MenuListProps) {
  return (
    <div role="menu" className="rv-menu">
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
    </div>
  )
}

export function ActionMenu({ label, icon, items }: ActionMenuProps) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLSpanElement>(null)
  const close = useCallback(() => setOpen(false), [])
  useDismiss(rootRef, { active: open, onDismiss: close })

  const select = (item: MenuItem) => {
    close()
    item.onSelect()
  }

  return (
    <span ref={rootRef} className="rv-menu-root">
      <button
        type="button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        className="rv-menu-trigger"
        onClick={() => setOpen((current) => !current)}
      >
        {icon}
      </button>
      {open && <MenuList items={items} onSelect={select} />}
    </span>
  )
}
