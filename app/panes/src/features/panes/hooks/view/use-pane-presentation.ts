import type { RefObject } from 'react'
import { useStore } from 'zustand'
import { usePaneViewPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'

const TABS = 'tabs'
const STACKED = 'stacked'
const TOP = 'top'
const IDE = 'ide'
type SidebarSide = 'left' | 'right'
type FacingEdge = typeof TOP | SidebarSide

function facingEdgeOf(presentation: string, sidebarPosition: SidebarSide): FacingEdge {
  if (presentation === STACKED) return TOP
  return sidebarPosition
}

export function usePhoneIdeCovers(): boolean {
  const ideOpen = useMobileScreenStore((s) => s.screen === IDE)
  const hasChat = useStore(windowPaneStore, (s) => Boolean(s.panes[s.activePaneId]?.chatId))
  return ideOpen && hasChat
}

export function usePanePresentation(
  pane: Pick<PaneGroup, 'chatId' | 'editorOpen' | 'editorTabIds' | 'chatSelected'>,
  sidebarPosition: SidebarSide,
  viewsContainerRef: RefObject<HTMLDivElement | null>,
) {
  const presentation = usePaneViewPresentation(pane.editorOpen ? viewsContainerRef : null)
  const hasChat = Boolean(pane.chatId)
  const chatFillsPane = hasChat && pane.editorTabIds.length === 0 && !pane.editorOpen
  const chatSelectedInTabsMode = pane.chatSelected !== false
  const showChatTab = hasChat && !chatFillsPane && presentation === TABS
  const chatVisibleAlongsideEditor = hasChat && !chatFillsPane && presentation !== TABS
  const showTopLevelHeader = !hasChat || chatFillsPane || presentation === TABS
  const tabsHideEditor = presentation === TABS && (!showChatTab || chatSelectedInTabsMode)
  const editorViewHidden = hasChat && (chatFillsPane || tabsHideEditor)
  const chatViewHidden = showChatTab && !chatSelectedInTabsMode
  const isStacked = hasChat && presentation === STACKED && !chatFillsPane
  const chatIsFirst = presentation === STACKED || sidebarPosition !== 'right'
  return {
    presentation,
    chatFillsPane,
    showChatTab,
    chatVisibleAlongsideEditor,
    showTopLevelHeader,
    editorViewHidden,
    chatViewHidden,
    isStacked,
    chatIsFirst,
    editorFacingChatEdge: facingEdgeOf(presentation, sidebarPosition),
  }
}
