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
import { MenuSearch } from '@/components/ui/dropdown/menu-search'
import { MenuItemsList } from '@/components/ui/context-menu/menu-items-list'
import { MenuPopover } from '@/components/ui/context-menu/menu-popover'
import { groupsOf, itemWith, menuWish } from '@/components/ui/context-menu/shell/shell-menu-wish'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { WishGroup } from '@/sdk/wish/part/wish-group'
import { useDropdownPosition } from '@/components/ui/dropdown-position/use-dropdown-position'

const SECTION_DIVIDER = 'my-0.5 border-border/70 border-t'

type DismissTargets = {
  menuRef: RefObject<HTMLDivElement | null>
  anchorRef: RefObject<HTMLElement | null> | null
  onClose: VoidFunction
  onEscape?: VoidFunction
}

function listenForDismiss({ anchorRef, menuRef, onClose, onEscape }: DismissTargets) {
  const returnFocus = onEscape ?? (() => anchorRef?.current?.focus())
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
    returnFocus()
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
  const { isOpen, onEscape } = props

  useEffect(() => {
    if (!isOpen) return
    return listenForDismiss({ anchorRef, menuRef, onClose, onEscape })
  }, [isOpen, onClose, onEscape, anchorRef, menuRef])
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
        <MenuSearch
          ref={search.searchRef}
          placeholder={props.searchPlaceholder ?? 'Search...'}
          value={search.searchQuery}
          onChange={(event) => handleQueryChange(event.target.value)}
          className="w-full"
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

function PageDropdown(props: DropdownProps) {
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

function wishGroups(props: DropdownProps): WishGroup[] {
  const sections = props.sections ?? [{ id: '', label: '', items: props.items ?? [] }]
  return sections.flatMap(({ label, items }) =>
    groupsOf(items).map((group) => (label ? { ...group, title: label } : group)),
  )
}

function anchorOf({ anchorRef, point }: DropdownProps) {
  return anchorRef?.current?.getBoundingClientRect() ?? point ?? { x: 0, y: 0 }
}

function ShellDropdown(props: DropdownProps) {
  const [anchor] = useState(() => anchorOf(props))
  const onAnswer = (answer: WishAnswer) => {
    if (answer.kind === 'pickEntry') itemWith(allItems(props), answer.entry)?.onClick()
    props.onClose()
  }
  useShellSheet(menuWish(wishGroups(props), anchor), onAnswer)
  return null
}

export function Dropdown(props: DropdownProps) {
  const isShellDrawn = useShellDraws('menu') && !props.children
  if (!isShellDrawn) return <PageDropdown {...props} />
  return props.isOpen ? <ShellDropdown {...props} /> : null
}
