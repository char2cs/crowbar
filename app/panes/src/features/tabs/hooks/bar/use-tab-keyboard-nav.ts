import { useCallback } from 'react'
import type { MutableRefObject } from 'react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

interface UseTabKeyboardNavOptions {
  sortedBuffers: PaneContent[]
  tabRefs: MutableRefObject<(HTMLDivElement | null)[]>
  onTabClick: (bufferId: string) => void
  onUpdateActivePath: (path: string) => void
  onAnnounce: (message: string) => void
  onCloseTab: (bufferId: string) => void
}

const NAVIGATION_KEYS = ['ArrowLeft', 'ArrowRight', 'Home', 'End']
const CLOSE_KEYS = ['Delete', 'Backspace']
const ACTIVATE_KEYS = ['Enter', ' ']

function unsavedSuffix(buffer: PaneContent) {
  return buffer.type === 'editor' && buffer.isDirty ? ', unsaved changes' : ''
}

function targetIndexFor(key: string, index: number, count: number): number | null {
  switch (key) {
    case 'ArrowLeft':
      return index > 0 ? index - 1 : null
    case 'ArrowRight':
      return index < count - 1 ? index + 1 : null
    case 'Home':
      return count > 0 ? 0 : null
    default:
      return count > 0 ? count - 1 : null
  }
}

function moveFocus(e: React.KeyboardEvent, index: number, nav: UseTabKeyboardNavOptions) {
  e.preventDefault()
  const target = targetIndexFor(e.key, index, nav.sortedBuffers.length)
  if (target === null) return
  const buffer = nav.sortedBuffers[target]
  nav.onTabClick(buffer.id)
  nav.onUpdateActivePath(buffer.path ?? '')
  nav.onAnnounce(`Switched to ${buffer.name}${unsavedSuffix(buffer)}`)
  nav.tabRefs.current[target]?.focus()
}

function closeFromKey(e: React.KeyboardEvent, buffer: PaneContent, nav: UseTabKeyboardNavOptions) {
  if (buffer.isPinned) return nav.onAnnounce(`Cannot close pinned tab ${buffer.name}`)
  e.preventDefault()
  nav.onAnnounce(`Closed ${buffer.name}`)
  nav.onCloseTab(buffer.id)
}

function activate(e: React.KeyboardEvent, buffer: PaneContent, nav: UseTabKeyboardNavOptions) {
  e.preventDefault()
  nav.onTabClick(buffer.id)
  nav.onUpdateActivePath(buffer.path ?? '')
  nav.onAnnounce(`Activated ${buffer.name}${unsavedSuffix(buffer)}`)
}

function handleTabKey(e: React.KeyboardEvent, index: number, nav: UseTabKeyboardNavOptions) {
  const buffer = nav.sortedBuffers[index]
  if (!buffer) return
  if (NAVIGATION_KEYS.includes(e.key)) return moveFocus(e, index, nav)
  if (CLOSE_KEYS.includes(e.key)) return closeFromKey(e, buffer, nav)
  if (ACTIVATE_KEYS.includes(e.key)) return activate(e, buffer, nav)
}

export function useTabKeyboardNav({
  sortedBuffers,
  tabRefs,
  onTabClick,
  onUpdateActivePath,
  onAnnounce,
  onCloseTab,
}: UseTabKeyboardNavOptions) {
  return useCallback(
    (e: React.KeyboardEvent, index: number) =>
      handleTabKey(e, index, {
        sortedBuffers,
        tabRefs,
        onTabClick,
        onUpdateActivePath,
        onAnnounce,
        onCloseTab,
      }),
    [sortedBuffers, onTabClick, onUpdateActivePath, onAnnounce, onCloseTab, tabRefs],
  )
}
