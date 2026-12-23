import { type RefObject, useCallback, useEffect, useRef, useState } from 'react'
import type { DropdownProps } from '@/components/ui/dropdown-position/dropdown-props'
import type { DropdownSection } from '@/components/ui/dropdown-position/dropdown-section'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'
import {
  allItems,
  filterItems,
  filterSections,
  handleMenuKeyDown,
} from '@/components/ui/dropdown-position/dropdown-navigation'
import { dropdownSectionLabelVariants } from '@/components/ui/context-menu/dropdown-styles'
import { Input } from '@/components/ui/input/input'
import { MenuItemsList } from '@/components/ui/context-menu/menu-items-list'
import { MenuPopover } from '@/components/ui/context-menu/menu-popover'
import { useDropdownPosition } from '@/components/ui/dropdown-position/use-dropdown-position'
import { MagnifyingGlass as Search } from '@phosphor-icons/react'

const SECTION_DIVIDER = 'my-0.5 border-border/70 border-t'

type DismissTargets = {
  menuRef: RefObject<HTMLDivElement | null>
  anchorRef: RefObject<HTMLElement | null> | null
  onClose: VoidFunction
}

function listenForDismiss({ anchorRef, menuRef, onClose }: DismissTargets) {
  const handleClickOutside = (e: MouseEvent) => {
    const target = e.target as Node
    if (menuRef.current?.contains(target)) return
    if (anchorRef?.current?.contains(target)) return
    onClose()
  }
  const handleEscape = (e: KeyboardEvent) => {
    if (e.key !== 'Escape') return
    e.preventDefault()
    e.stopPropagation()
    e.stopImmediatePropagation()
    onClose()
    anchorRef?.current?.focus()
  }

  document.addEventListener('mousedown', handleClickOutside)
  document.addEventListener('keydown', handleEscape, true)

  return () => {
    document.removeEventListener('mousedown', handleClickOutside)
    document.removeEventListener('keydown', handleEscape, true)
  }
}

function useDropdownDismiss(props: DropdownProps, targets: DismissTargets) {
  const { anchorRef, menuRef, onClose } = targets
  const { isOpen } = props

  useEffect(() => {
    if (!isOpen) return
    return listenForDismiss({ anchorRef, menuRef, onClose })
  }, [isOpen, onClose, anchorRef, menuRef])
}

function useDropdownSearch(props: DropdownProps) {
  const { isOpen, searchable } = props
  const searchRef = useRef<HTMLInputElement>(null)
  const [searchQuery, setSearchQuery] = useState('')
  const [focusIndex, setFocusIndex] = useState(-1)
  const reset = useCallback(() => {
    setSearchQuery('')
    setFocusIndex(-1)
  }, [])

  useEffect(() => {
    if (!isOpen) return
    if (searchable) requestAnimationFrame(() => searchRef.current?.focus())
    return reset
  }, [isOpen, searchable, reset])

  return { focusIndex, searchQuery, searchRef, setFocusIndex, setSearchQuery }
}

type SearchFieldProps = {
  inputRef: RefObject<HTMLInputElement | null>
  placeholder: string | undefined
  query: string
  onQueryChange: (query: string) => void
}

function SearchField({ inputRef, onQueryChange, placeholder, query }: SearchFieldProps) {
  return (
    <div className="border-border/60 border-b px-1.5 pb-1.5 pt-0.5">
      <Input
        ref={inputRef}
        type="text"
        placeholder={placeholder ?? 'Search...'}
        value={query}
        onChange={(e) => onQueryChange(e.target.value)}
        leftIcon={Search}
        className="w-full"
      />
    </div>
  )
}

type SectionListProps = { sections: DropdownSection[]; onItemSelect: VoidFunction | undefined }

function DropdownSectionList({ onItemSelect, sections }: SectionListProps) {
  return sections.map((section, index) => (
    <div key={section.id}>
      {index > 0 && <div className={SECTION_DIVIDER} />}
      {section.label && <div className={dropdownSectionLabelVariants()}>{section.label}</div>}
      <MenuItemsList items={section.items} onItemSelect={onItemSelect} />
    </div>
  ))
}

function resolvePositioning(props: DropdownProps) {
  const anchorRef = props.anchorRef ?? null

  return {
    anchorRef,
    anchorSide: props.anchorSide ?? 'bottom',
    anchorAlign: props.anchorAlign ?? 'start',
    point: anchorRef ? null : (props.point ?? null),
  }
}

type MenuHandlerInput = {
  items: MenuItem[]
  onSelect: VoidFunction | undefined
  search: ReturnType<typeof useDropdownSearch>
}

function useMenuHandlers({ items, onSelect, search }: MenuHandlerInput) {
  const { focusIndex, setFocusIndex, setSearchQuery } = search
  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) =>
      handleMenuKeyDown(e, { items, focusIndex, setFocusIndex, onSelect }),
    [items, focusIndex, setFocusIndex, onSelect],
  )
  const handleQueryChange = useCallback(
    (query: string) => {
      setSearchQuery(query)
      setFocusIndex(-1)
    },
    [setFocusIndex, setSearchQuery],
  )

  return { handleKeyDown, handleQueryChange }
}

function useDropdownController(props: DropdownProps) {
  const { closeOnSelect = true, isOpen, onClose } = props
  const menuRef = useRef<HTMLDivElement>(null)
  const search = useDropdownSearch(props)
  const positioning = resolvePositioning(props)
  const contentKey = search.searchQuery
  const position = useDropdownPosition({
    isOpen,
    menuRef,
    ...positioning,
    style: props.style,
    contentKey,
  })
  const onSelect = closeOnSelect ? onClose : undefined
  const items = filterItems(allItems(props), contentKey)
  const handlers = useMenuHandlers({ items, onSelect, search })

  useDropdownDismiss(props, { menuRef, anchorRef: positioning.anchorRef, onClose })

  return { ...handlers, items, menuRef, onSelect, position, positioning, search }
}

type DropdownContentProps = {
  props: DropdownProps
  controller: ReturnType<typeof useDropdownController>
}

function DropdownContent({ controller, props }: DropdownContentProps) {
  const { handleQueryChange, items, onSelect, search } = controller
  const sections = filterSections(props.sections ?? [], search.searchQuery)

  return (
    <>
      {props.searchable && (
        <SearchField
          inputRef={search.searchRef}
          placeholder={props.searchPlaceholder}
          query={search.searchQuery}
          onQueryChange={handleQueryChange}
        />
      )}
      {props.children}
      {props.items != null && (
        <MenuItemsList items={items} focusIndex={search.focusIndex} onItemSelect={onSelect} />
      )}
      {props.sections != null && (
        <DropdownSectionList sections={sections} onItemSelect={onSelect} />
      )}
    </>
  )
}

export function Dropdown(props: DropdownProps) {
  const controller = useDropdownController(props)
  const { menuRef, position, positioning } = controller

  return (
    <MenuPopover
      isOpen={props.isOpen}
      menuRef={menuRef}
      portalContainer={props.portalContainer}
      className={props.className}
      style={{ visibility: position.isPositioned ? 'visible' : 'hidden', ...props.style }}
      animated={props.animated ?? true}
      side={position.resolvedSide}
      align={positioning.anchorAlign}
    >
      <div role="menu" className={props.menuClassName} onKeyDown={controller.handleKeyDown}>
        <DropdownContent props={props} controller={controller} />
      </div>
    </MenuPopover>
  )
}
