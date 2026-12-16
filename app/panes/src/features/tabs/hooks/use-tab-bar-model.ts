import { useSensor, useSensors } from '@dnd-kit/core'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { MutableRefObject, RefObject } from 'react'
import { useStore } from 'zustand'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import { usePaneById, usePaneActions } from '@/features/workspace/stores/hooks/use-pane-store'
import { useBufferActions } from '@/features/workspace/stores/hooks/use-buffer-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import { togglePaneEditor } from '@/features/panes/lib/pane-command-actions'
import { usePaneCanReviewBranch } from '@/features/panes/hooks/use-pane-can-review-branch'
import { useHasViewStrip } from '@/features/panes/hooks/use-tab-view-ids'
import { useSettingsStore } from '@/features/settings/store'
import { hasUnsavedEdits, type PaneContent } from '@/features/panes/types/pane-content'
import { useSidebarStore } from '@/features/layout/stores/sidebar-store'
import { useSidebar } from '@/components/ui/sidebar'
import { usePaneNewTabActions } from './use-pane-new-tab-actions'
import { useBufferDisplayName } from './use-buffer-display-name'
import { useTabKeyboardNav } from './use-tab-keyboard-nav'
import { useTabDrag } from './use-tab-drag'
import { useTabBarScroll } from './use-tab-bar-scroll'
import { useRenderedPaneBuffers } from './use-rendered-pane-buffers'
import type { TabMenuState } from '../components/tab-bar-context-menu'
import { NoDndPointerSensor } from '../lib/no-dnd-pointer-sensor'

const SENSOR_ACTIVATION_DISTANCE = 6
const CONTEXT_MENU_OFFSET_Y = 4

interface TabBarModelOptions {
  paneId?: string
  wsId?: string | null
  onTabClick?: (bufferId: string) => void
  showChatTab: boolean
}

function pinnedFirst(buffers: readonly PaneContent[]): PaneContent[] {
  return [...buffers].sort((a, b) => Number(!!b.isPinned) - Number(!!a.isPinned))
}

function switchAnnouncement(buffer: PaneContent): string {
  const unsaved = hasUnsavedEdits(buffer) ? ', unsaved changes' : ''
  return `Switched to ${buffer.name}${unsaved}`
}

function revealTab(tab: HTMLElement | null | undefined, container: HTMLElement | null): void {
  if (!tab || !container) return
  const tabRect = tab.getBoundingClientRect()
  const containerRect = container.getBoundingClientRect()
  const outside = tabRect.left < containerRect.left || tabRect.right > containerRect.right
  if (outside) tab.scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'center' })
}

function tabRefSetter(slots: MutableRefObject<(HTMLDivElement | null)[]>, index: number) {
  return (el: HTMLDivElement | null) => {
    slots.current[index] = el
  }
}

function usePaneTabs({ paneId, showChatTab }: TabBarModelOptions) {
  const globalActiveId = useStore(
    windowPaneStore,
    (s) => s.paneActions.getActivePane()?.activeEditorTabId ?? null,
  )
  const pane = usePaneById(paneId ?? '')
  const paneBufferIds = pane?.editorTabIds ?? []
  const buffers = useRenderedPaneBuffers(paneBufferIds)
  const candidate = pane ? pane.activeEditorTabId : globalActiveId
  const activeBufferId = buffers.some((buffer) => buffer.id === candidate) ? candidate : null
  const sortedBuffers = useMemo(() => pinnedFirst(buffers), [buffers])
  const sortedBufferIds = useMemo(() => sortedBuffers.map((buffer) => buffer.id), [sortedBuffers])
  const hasEditorTabs = paneBufferIds.length > 0
  const chatIsSelected = showChatTab && pane?.chatSelected !== false
  const isEmptyPane = pane !== null && !pane.chatId && !hasEditorTabs
  return {
    pane,
    buffers,
    sortedBuffers,
    sortedBufferIds,
    activeBufferId,
    hasEditorTabs,
    chatIsSelected,
    isEmptyPane,
  }
}

function useTabPin() {
  const { pinBuffer, unpinBuffer } = useBufferActions()
  return useCallback(
    (bufferId: string) => {
      const buf = windowPaneStore.getState().buffers.find((b) => b.id === bufferId)
      if (buf) (buf.isPinned ? unpinBuffer : pinBuffer)(bufferId)
    },
    [pinBuffer, unpinBuffer],
  )
}

function useTabClose(paneId: string | undefined) {
  const { removeEditorTabFromPane } = usePaneActions()
  const { closeBuffer, setPendingClose } = useBufferActions()
  return useCallback(
    (bufferId: string) => {
      const buf = windowPaneStore.getState().buffers.find((b) => b.id === bufferId)
      if (buf?.isUncloseable) return
      const unsaved = buf !== undefined && hasUnsavedEdits(buf)
      if (unsaved && paneId) setPendingClose({ bufferId, paneId })
      if (unsaved) return
      if (paneId) removeEditorTabFromPane(paneId, bufferId)
      closeBuffer(bufferId)
    },
    [closeBuffer, paneId, removeEditorTabFromPane, setPendingClose],
  )
}

function useTabActivation(paneId: string | undefined, onTabClick?: (bufferId: string) => void) {
  const { setActivePane, activateEditorTabInPane, activateChatInPane } = usePaneActions()
  const handleTabClick = useCallback(
    (bufferId: string) => {
      if (paneId) activateEditorTabInPane(paneId, bufferId)
      if (paneId) setActivePane(paneId)
      onTabClick?.(bufferId)
    },
    [activateEditorTabInPane, onTabClick, paneId, setActivePane],
  )
  const handleChatTabSelect = useCallback(() => {
    if (!paneId) return
    activateChatInPane(paneId)
    setActivePane(paneId)
  }, [activateChatInPane, paneId, setActivePane])
  return { handleTabClick, handleChatTabSelect }
}

function useTabSelection(
  handleTabClick: (bufferId: string) => void,
  externalTabClick?: (bufferId: string) => void,
) {
  const updateActivePath = useSidebarStore((s) => s.updateActivePath)
  const [srAnnouncement, setSrAnnouncement] = useState<string>('')
  const handleTabSelect = useCallback(
    (buffer: PaneContent) => {
      const select = externalTabClick ?? handleTabClick
      select(buffer.id)
      updateActivePath(buffer.path ?? '')
      setSrAnnouncement(switchAnnouncement(buffer))
    },
    [externalTabClick, handleTabClick, updateActivePath],
  )
  return { handleTabSelect, srAnnouncement, setSrAnnouncement, updateActivePath }
}

function useTabRefs(
  sortedBuffers: PaneContent[],
  activeBufferId: string | null,
  scrollRef: RefObject<HTMLDivElement | null>,
) {
  const tabRefs = useRef<(HTMLDivElement | null)[]>([])
  const tabRefCallbacks = useRef(new Map<number, (el: HTMLDivElement | null) => void>())
  const getTabRefCallback = useCallback((index: number) => {
    const cached = tabRefCallbacks.current.get(index)
    if (cached) return cached
    const callback = tabRefSetter(tabRefs, index)
    tabRefCallbacks.current.set(index, callback)
    return callback
  }, [])
  useEffect(() => {
    const activeIndex = sortedBuffers.findIndex((buffer) => buffer.id === activeBufferId)
    revealTab(tabRefs.current[activeIndex], scrollRef.current)
  }, [activeBufferId, sortedBuffers, scrollRef])
  useEffect(() => {
    tabRefs.current = tabRefs.current.slice(0, sortedBuffers.length)
  }, [sortedBuffers.length])
  return { tabRefs, getTabRefCallback }
}

function useTabKeyHandler(options: Parameters<typeof useTabKeyboardNav>[0]) {
  const handleKeyDown = useTabKeyboardNav(options)
  const handleKeyDownRef = useRef(handleKeyDown)
  handleKeyDownRef.current = handleKeyDown
  return useCallback(
    (e: React.KeyboardEvent, index: number) => handleKeyDownRef.current(e, index),
    [],
  )
}

function useTabOverflow(
  sortedBuffers: PaneContent[],
  buffers: PaneContent[],
  onSelect: (buffer: PaneContent) => void,
) {
  const getBufferDisplayName = useBufferDisplayName({ buffers })
  const overflowTabs = useMemo(
    () => sortedBuffers.map((buffer) => ({ id: buffer.id, name: getBufferDisplayName(buffer) })),
    [sortedBuffers, getBufferDisplayName],
  )
  const handleOverflowSelect = useCallback(
    (id: string) => {
      const buffer = sortedBuffers.find((b) => b.id === id)
      if (buffer) onSelect(buffer)
    },
    [sortedBuffers, onSelect],
  )
  return { getBufferDisplayName, overflowTabs, handleOverflowSelect }
}

function useTabReorder(paneId: string | undefined, sortedBufferIds: string[]) {
  const { reorderEditorTabs } = usePaneActions()
  return useCallback(
    (startIndex: number, endIndex: number) => {
      const tabId = sortedBufferIds[startIndex]
      if (paneId && tabId) reorderEditorTabs(paneId, tabId, endIndex)
    },
    [paneId, reorderEditorTabs, sortedBufferIds],
  )
}

interface ReopenContext {
  isBottomPane: boolean
  left: boolean
  right: boolean
  top: boolean
}

function useSidebarReopen(context: ReopenContext) {
  const sidebarPosition = useSettingsStore((s) => s.settings.sidebarPosition)
  const { open: sidebarOpen, toggleSidebar } = useSidebar()
  const hasViewStrip = useHasViewStrip()
  const { isBottomPane } = context
  const reopenable = !sidebarOpen && !isBottomPane && context.top
  const showToggleLeft = reopenable && sidebarPosition === 'left' && context.left
  const showToggleRight = reopenable && sidebarPosition === 'right' && context.right
  return {
    sidebarPosition,
    sidebarControl: { isBottomPane, sidebarOpen, sidebarPosition, onToggleSidebar: toggleSidebar },
    showToggleLeft,
    showToggleRight,
    showReadoutLeft: showToggleLeft && !hasViewStrip,
    showReadoutRight: showToggleRight && !hasViewStrip,
  }
}

function useTabBarData({ paneId, onTabClick, showChatTab }: TabBarModelOptions) {
  const tabs = usePaneTabs({ paneId, showChatTab })
  const { handleTabClick, handleChatTabSelect } = useTabActivation(paneId, onTabClick)
  const handleTabPin = useTabPin()
  const handleTabClose = useTabClose(paneId)
  const selection = useTabSelection(handleTabClick, onTabClick)
  const reorderBuffers = useTabReorder(paneId, tabs.sortedBufferIds)
  const drag = useTabDrag({
    sortedBuffers: tabs.sortedBuffers,
    onTabSelect: selection.handleTabSelect,
    onTabClick: handleTabClick,
    onReorderBuffers: reorderBuffers,
  })
  return {
    ...tabs,
    ...selection,
    ...drag,
    handleTabClick,
    handleChatTabSelect,
    handleTabPin,
    handleTabClose,
  }
}

function useTabBarChrome({ paneId, wsId }: TabBarModelOptions, draggedBufferId: string | null) {
  const sidebarPosition = useSettingsStore((s) => s.settings.sidebarPosition)
  const scroll = useTabBarScroll({ sidebarPosition, draggedBufferId })
  const isBottomPane = paneId === BOTTOM_PANE_ID
  const reopen = useSidebarReopen({
    isBottomPane,
    left: scroll.isAtLeftEdge,
    right: scroll.isAtRightEdge,
    top: scroll.isAtTopEdge,
  })
  const sensors = useSensors(
    useSensor(NoDndPointerSensor, {
      activationConstraint: { distance: SENSOR_ACTIVATION_DISTANCE },
    }),
  )
  const { onNewTab } = usePaneNewTabActions(wsId, paneId ?? '')
  const canReview = usePaneCanReviewBranch(paneId ?? '', wsId ?? null)
  const handleToggleSplit = useCallback(() => {
    if (paneId) togglePaneEditor(paneId)
  }, [paneId])
  return { ...scroll, ...reopen, isBottomPane, sensors, onNewTab, canReview, handleToggleSplit }
}

function useTabBarItems(
  data: ReturnType<typeof useTabBarData>,
  scrollRef: RefObject<HTMLDivElement | null>,
) {
  const { sortedBuffers, activeBufferId, handleTabClose } = data
  const overflow = useTabOverflow(sortedBuffers, data.buffers, data.handleTabSelect)
  const { tabRefs, getTabRefCallback } = useTabRefs(sortedBuffers, activeBufferId, scrollRef)
  const { clearPositionCache } = useEditorStateStore.use.actions()
  const closeTab = useCallback(
    (bufferId: string) => {
      handleTabClose(bufferId)
      clearPositionCache(bufferId)
    },
    [clearPositionCache, handleTabClose],
  )
  const handleTabKeyDown = useTabKeyHandler({
    sortedBuffers,
    tabRefs,
    onTabClick: data.handleTabClick,
    onUpdateActivePath: data.updateActivePath,
    onAnnounce: data.setSrAnnouncement,
    onCloseTab: closeTab,
  })
  return { ...overflow, getTabRefCallback, closeTab, handleTabKeyDown }
}

function useTabPointer(buffers: PaneContent[], closeTab: (bufferId: string) => void) {
  const { promotePreview } = useBufferActions()
  const [contextMenu, setContextMenu] = useState<TabMenuState>({
    isOpen: false,
    position: { x: 0, y: 0 },
    buffer: null,
  })
  const handleContextMenu = useCallback((e: React.MouseEvent, buffer: PaneContent) => {
    e.preventDefault()
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
    const position = { x: rect.left + rect.width * 0.5, y: rect.bottom + CONTEXT_MENU_OFFSET_Y }
    setContextMenu({ isOpen: true, position, buffer })
  }, [])
  const closeContextMenu = useCallback(() => {
    setContextMenu((menu) => ({ ...menu, isOpen: false }))
  }, [])
  const handleDoubleClick = useCallback(
    (e: React.MouseEvent, buffer: PaneContent) => {
      e.preventDefault()
      e.stopPropagation()
      if (buffer.isPreview) promotePreview(buffer.id)
    },
    [promotePreview],
  )
  const handleContextMenuCloseTab = useCallback(
    (bufferId: string) => {
      if (buffers.some((b) => b.id === bufferId)) closeTab(bufferId)
    },
    [buffers, closeTab],
  )
  return {
    contextMenu,
    handleContextMenu,
    closeContextMenu,
    handleDoubleClick,
    handleContextMenuCloseTab,
  }
}

export function useTabBarModel(options: TabBarModelOptions) {
  const data = useTabBarData(options)
  const chrome = useTabBarChrome(options, data.draggedBufferId)
  const items = useTabBarItems(data, chrome.scrollRef)
  const pointer = useTabPointer(data.buffers, items.closeTab)
  return { ...data, ...chrome, ...items, ...pointer }
}
