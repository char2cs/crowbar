import {
  memo,
  useRef,
  type ComponentProps,
  type ReactNode,
  type RefObject,
  type CSSProperties,
} from 'react'
import { useStore } from 'zustand'
import { useNavigate } from '@tanstack/react-router'
import { useSidebar } from '@/components/ui/sidebar/sidebar-context'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { RecentsViewRow } from '@/components/sidebar/recents/recents-view-row'
import { focusRecent, closeRecent } from '@/components/sidebar/recents/recents-actions'
import {
  performRecentsDrop,
  performSidebarPaneDrop,
} from '@/components/sidebar/drop/pane-drop-actions'
import { useSidebarDrag } from '@/components/sidebar/drag-session/use-sidebar-drag'
import { DragGhost } from '@/components/layout/drag-ghost/drag-ghost'
import { DragGhostRows } from '@/components/layout/drag-ghost/drag-ghost-rows'
import { DropIndicator } from '@/components/layout/drop-indicator/drop-indicator'
import { recentsRowOf, registerRecentsRow } from '@/components/sidebar/recents/recents-row-registry'
import { BuildReadout } from '@/components/layout/readout/build-readout'
import { useTabViewIds } from '@/features/panes/hooks/view/use-tab-view-ids'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { viewChatIds, viewMembers } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { usePaneTopRowEdges } from '@/features/tabs/hooks/bar/use-pane-top-row-edges'
import { PaneTopRow } from '../header/pane-top-row'
import TabNavigationButtons from '../button/tab-navigation-buttons'

const TAB_MAX_WIDTH_PX = 240
const TAB_MIN_WIDTH_PX = 112

type SidebarPosition = ComponentProps<typeof TabNavigationButtons>['sidebarPosition']
type TabStripDrag = ReturnType<typeof useTabStripDrag>

function viewSubjects(rowId: string): SidebarRow[] {
  const { panes, views } = windowPaneStore.getState()
  const viewId = panes[chatPaneIndex(panes).get(rowId) ?? '']?.viewId
  if (!viewId) return []
  return viewChatIds({ panes, views }, viewId).flatMap((id) => recentsRowOf(id) ?? [])
}

function useTabStripDrag(scrollRef: RefObject<HTMLDivElement | null>) {
  return useSidebarDrag({
    scrollRef,
    strip: () => scrollRef.current,
    subjectsFor: viewSubjects,
    onDrop: performRecentsDrop,
    onPaneDrop: performSidebarPaneDrop,
  })
}

interface SidebarToggleProps {
  sidebarOpen: boolean
  sidebarPosition: SidebarPosition
  onToggleSidebar: () => void
}

function SidebarToggle({ sidebarOpen, sidebarPosition, onToggleSidebar }: SidebarToggleProps) {
  return (
    <div className="flex h-8 shrink-0 items-center">
      <TabNavigationButtons
        isBottomPane={false}
        sidebarOpen={sidebarOpen}
        sidebarPosition={sidebarPosition}
        onToggleSidebar={onToggleSidebar}
      />
    </div>
  )
}

interface ViewTabStripProps {
  scrollRef: RefObject<HTMLDivElement | null>
  viewIds: readonly string[]
  drag: TabStripDrag
}

function ViewTabStrip({ scrollRef, viewIds, drag }: ViewTabStripProps) {
  const navigate = useNavigate()
  return (
    <div
      ref={scrollRef}
      data-testid="view-tabs"
      data-view-tab-strip
      role="tablist"
      aria-label="Open views"
      data-drop-axis="x"
      data-tauri-drag-region
      className="tab-scrollbar -my-1 flex min-w-0 flex-1 items-center overflow-x-auto overflow-y-hidden py-1"
    >
      {viewIds.map((viewId) => (
        <ViewTabSlot key={viewId} viewId={viewId}>
          <RecentsViewRow
            viewId={viewId}
            onFocus={(id) => focusRecent(id, navigate)}
            onClose={closeRecent}
            drag={drag}
            registerRow={registerRecentsRow}
          />
        </ViewTabSlot>
      ))}
    </div>
  )
}

function TabDragOverlay({ drag }: { drag: TabStripDrag }) {
  return (
    <>
      {drag.dragging && <DropIndicator ref={drag.attachDropLine} />}
      {drag.ghostRows && (
        <DragGhost ref={drag.ghostRef} origin={drag.ghostOrigin}>
          <DragGhostRows rows={drag.ghostRows} />
        </DragGhost>
      )}
    </>
  )
}

export const ViewTabsRow = memo(function ViewTabsRow() {
  const viewIds = useTabViewIds()
  const sidebarPosition = useSettingsStore((s) => s.settings.sidebarPosition)
  const { open: sidebarOpen, toggleSidebar } = useSidebar()
  const { rowRef, isAtLeftEdge, isAtRightEdge, isAtTopEdge } = usePaneTopRowEdges(sidebarPosition)
  const scrollRef = useRef<HTMLDivElement>(null)
  const drag = useTabStripDrag(scrollRef)

  if (viewIds.length === 0) return null

  const toggle = (
    <SidebarToggle
      sidebarOpen={sidebarOpen}
      sidebarPosition={sidebarPosition}
      onToggleSidebar={toggleSidebar}
    />
  )
  return (
    <PaneTopRow
      rowRef={rowRef}
      isBottomPane={false}
      isAtLeftEdge={isAtLeftEdge}
      isAtTopEdge={isAtTopEdge}
      className="chrome-surface bg-transparent py-0 pr-2"
    >
      {!sidebarOpen && sidebarPosition === 'left' && isAtLeftEdge && toggle}
      <ViewTabStrip scrollRef={scrollRef} viewIds={viewIds} drag={drag} />
      {!sidebarOpen && (
        <div className="relative w-0 shrink-0 self-stretch">
          <BuildReadout className="right-2" />
        </div>
      )}
      {!sidebarOpen && sidebarPosition === 'right' && isAtRightEdge && toggle}
      <TabDragOverlay drag={drag} />
    </PaneTopRow>
  )
})

function tabSlotStyle(): CSSProperties {
  return {
    flex: `1 1 ${TAB_MAX_WIDTH_PX}px`,
    minWidth: TAB_MIN_WIDTH_PX,
    maxWidth: TAB_MAX_WIDTH_PX,
  }
}

function ViewTabSlot({ viewId, children }: { viewId: string; children: ReactNode }) {
  const hasMembers = useStore(windowPaneStore, (s) => viewMembers(s, viewId).length > 0)
  const pinned = useStore(windowPaneStore, (s) => !!s.views[viewId]?.pinned)
  if (!hasMembers) return null
  return (
    <div data-pinned={pinned || undefined} style={tabSlotStyle()}>
      {children}
    </div>
  )
}
