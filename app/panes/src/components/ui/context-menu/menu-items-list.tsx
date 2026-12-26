import { type RefObject, useEffect, useRef } from 'react'
import { dropdownItemVariants } from '@/components/ui/context-menu/dropdown-styles'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'
import { cn } from '@/lib/styling/class-names'

const SEPARATOR_CLASS = 'my-0.5 border-border/70 border-t'

interface MenuItemsListProps {
  items: MenuItem[]
  onItemSelect?: () => void
  className?: string
  itemClassName?: string
  focusIndex?: number
}

type MenuItemRowProps = {
  item: MenuItem
  isFocused: boolean
  itemClassName: string | undefined
  itemRefs: RefObject<(HTMLButtonElement | null)[]>
  position: number
  onItemSelect: VoidFunction | undefined
}

function MenuItemRow({
  isFocused,
  item,
  itemClassName,
  itemRefs,
  onItemSelect,
  position,
}: MenuItemRowProps) {
  const handleClick = () => {
    if (item.disabled) return
    item.onClick()
    onItemSelect?.()
  }
  const setRef = (el: HTMLButtonElement | null) => {
    if (!item.disabled) itemRefs.current[position] = el
  }
  const variant = { disabled: item.disabled, focused: isFocused }

  return (
    <button
      ref={setRef}
      type="button"
      role="menuitem"
      onClick={handleClick}
      disabled={item.disabled}
      className={cn(dropdownItemVariants(variant), itemClassName, item.className)}
    >
      {item.icon && <span className="size-3 shrink-0">{item.icon}</span>}
      <span className="min-w-0 flex-1 truncate whitespace-nowrap">{item.label}</span>
      {item.keybinding && (
        <span className="ui-text-sm ml-8 shrink-0 whitespace-nowrap text-muted-foreground">
          {item.keybinding}
        </span>
      )}
    </button>
  )
}

function selectablePosition(items: MenuItem[], index: number) {
  return items.slice(0, index).filter((item) => !item.separator).length
}

type MenuEntryProps = Omit<MenuItemRowProps, 'isFocused' | 'position'> & {
  focusIndex: number
  items: MenuItem[]
  index: number
}

function MenuEntry({ focusIndex, index, items, ...rowProps }: MenuEntryProps) {
  const position = selectablePosition(items, index)

  if (rowProps.item.separator) return <div className={SEPARATOR_CLASS} />

  return <MenuItemRow {...rowProps} isFocused={position === focusIndex} position={position} />
}

export function MenuItemsList({
  items,
  onItemSelect,
  className,
  itemClassName,
  focusIndex = -1,
}: MenuItemsListProps) {
  const itemRefs = useRef<(HTMLButtonElement | null)[]>([])

  useEffect(() => {
    if (focusIndex >= 0) itemRefs.current[focusIndex]?.scrollIntoView({ block: 'nearest' })
  }, [focusIndex])

  return (
    <div className={className}>
      {items.map((item, index) => (
        <MenuEntry
          key={item.id}
          item={item}
          items={items}
          index={index}
          focusIndex={focusIndex}
          itemClassName={itemClassName}
          itemRefs={itemRefs}
          onItemSelect={onItemSelect}
        />
      ))}
    </div>
  )
}
