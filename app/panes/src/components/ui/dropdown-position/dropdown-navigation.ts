import type { Dispatch, KeyboardEvent, SetStateAction } from 'react'
import type { DropdownProps } from '@/components/ui/dropdown-position/dropdown-props'
import type { DropdownSection } from '@/components/ui/dropdown-position/dropdown-section'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'
import { matchesSearchQuery } from '@/lib/search/search-match'

const ENTER_KEY = 'Enter'

const FOCUS_MOVES: Record<string, (current: number, count: number) => number> = {
  ArrowDown: (current, count) => (current + 1) % count,
  ArrowUp: (current, count) => (current <= 0 ? count - 1 : current - 1),
  Home: () => 0,
  End: (_current, count) => count - 1,
}

type KeyboardNavigation = {
  items: MenuItem[]
  focusIndex: number
  setFocusIndex: Dispatch<SetStateAction<number>>
  onSelect: VoidFunction | undefined
}

function matches(query: string, item: MenuItem) {
  return !item.separator && matchesSearchQuery(query, [item.label])
}

function hasQuery(query: string) {
  return query.trim() !== ''
}

export function allItems(props: DropdownProps): MenuItem[] {
  if (props.items != null) return props.items

  return props.sections?.flatMap((section) => section.items) ?? []
}

export function filterItems(items: MenuItem[], query: string) {
  return hasQuery(query) ? items.filter((item) => matches(query, item)) : items
}

function filterSection(section: DropdownSection, query: string) {
  return { ...section, items: section.items.filter((item) => matches(query, item)) }
}

export function filterSections(sections: DropdownSection[], query: string) {
  if (!hasQuery(query)) return sections

  return sections.flatMap((section) => {
    const filtered = filterSection(section, query)
    return filtered.items.length > 0 ? [filtered] : []
  })
}

export function handleMenuKeyDown(event: KeyboardEvent, navigation: KeyboardNavigation) {
  const items = navigation.items.filter((item) => !item.separator && !item.disabled)
  const move = FOCUS_MOVES[event.key]

  if (items.length === 0) return

  if (move) {
    event.preventDefault()
    navigation.setFocusIndex((current) => move(current, items.length))
    return
  }

  if (event.key !== ENTER_KEY) return

  event.preventDefault()
  items[navigation.focusIndex]?.onClick()

  if (items[navigation.focusIndex]) navigation.onSelect?.()
}
