import { useCallback, useMemo, useRef, type ReactNode, type RefObject } from 'react'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { buildPaneContentStyle } from '../lib/layout/pane-border'
import { useSidebarOptional } from '@/components/ui/sidebar/sidebar-context'
import { cn } from '@/lib/styling/class-names'
import { ROOT_PANE_POSITION, type PanePosition } from '../types/pane/pane-position'
import TabBar from '@/features/tabs/components/bar/tab-bar'
import { ChatOnlyPaneHeader } from '@/features/tabs/components/header/chat-only-pane-header'
import {
  useIsActivePane,
  usePaneActions,
  useVisiblePaneCount,
} from '@/features/workspace/stores/hooks/use-pane-store'
import type { PaneGroup } from '../types/pane/pane-group'
import { PANE_DROP_ATTR } from '@/components/sidebar/drag/sidebar-drag-hover'
import { SplitDropOverlay } from './split/split-drop-overlay'
import { PaneAccentRing } from './pane-accent-ring'
import { PaneHandle } from './split/pane-handle'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import { usePaneWorkspace } from '../hooks/view/use-pane-workspace'
import { usePaneDropHandlers } from '../hooks/use-pane-drop-handlers'
import { usePanePresentation } from '../hooks/view/use-pane-presentation'
import { usePaneActivation } from '../hooks/use-pane-activation'
import { PaneViews } from './pane-views'

type Presentation = ReturnType<typeof usePanePresentation>
type DropState = ReturnType<typeof usePaneDropHandlers>
type PaneWorkspace = ReturnType<typeof usePaneWorkspace>

interface PaneContainerProps {
  pane: PaneGroup
  position?: PanePosition
  showing?: boolean
}

function usePaneChrome({ pane, position, showing }: Required<PaneContainerProps>) {
  const isActiveInStore = useIsActivePane(pane.id)
  const { activateEditorTabInPane, setActivePane } = usePaneActions()
  const workspace = usePaneWorkspace(pane)
  const sidebarPosition = useSettingsStore((state) => state.settings.sidebarPosition)
  const visiblePaneCount = useVisiblePaneCount()
  const sidebarOpen = useSidebarOptional()?.open ?? true
  const isActivePane = showing && isActiveInStore
  const paneContentStyle = useMemo(
    () => buildPaneContentStyle(position, { side: sidebarPosition, open: sidebarOpen }),
    [position, sidebarPosition, sidebarOpen],
  )

  const handlePaneClick = useCallback(() => {
    if (!isActivePane) setActivePane(pane.id)
  }, [isActivePane, pane.id, setActivePane])

  const handleTabClick = useCallback(
    (tabId: string) => {
      activateEditorTabInPane(pane.id, tabId)
      setActivePane(pane.id)
    },
    [pane.id, activateEditorTabInPane, setActivePane],
  )

  return {
    workspace,
    sidebarPosition,
    sidebarOpen,
    isActivePane,
    showActiveBorder: isActivePane && visiblePaneCount > 1,
    paneContentStyle,
    handlePaneClick,
    handleTabClick,
  }
}

function PaneHeader({
  pane,
  workspace,
  presentation,
  onTabClick,
}: {
  pane: PaneGroup
  workspace: PaneWorkspace
  presentation: Presentation
  onTabClick: (tabId: string) => void
}) {
  return (
    <WorkspaceStoreContext.Provider value={workspace.chatStore}>
      {presentation.chatFillsPane ? (
        <ChatOnlyPaneHeader pane={pane} wsId={workspace.chatWsId} />
      ) : (
        <TabBar
          paneId={pane.id}
          wsId={workspace.chatWsId}
          onTabClick={onTabClick}
          showChatTab={presentation.showChatTab}
        />
      )}
    </WorkspaceStoreContext.Provider>
  )
}

function isPlainDragOver(drop: DropState): boolean {
  return drop.isDragOver && !drop.isTabDragOver && !drop.internalHoverZone
}

function dragHandlers(drop: DropState) {
  return {
    onDragOver: drop.handleDragOver,
    onDragLeave: drop.handleDragLeave,
    onDrop: drop.handleDrop,
  }
}

function DropOverlays({ drop }: { drop: DropState }) {
  return (
    <>
      {isPlainDragOver(drop) && (
        <div className="pointer-events-none absolute inset-0 z-40 bg-secondary/10" />
      )}
      <SplitDropOverlay
        visible={drop.isTabDragOver || !!drop.internalHoverZone}
        onDrop={drop.handleSplitDrop}
        activeZoneOverride={drop.internalHoverZone}
      />
    </>
  )
}

function PaneContent({
  pane,
  chrome,
  drop,
  presentation,
  viewsContainerRef,
  showing,
}: {
  pane: PaneGroup
  chrome: ReturnType<typeof usePaneChrome>
  drop: DropState
  presentation: Presentation
  viewsContainerRef: RefObject<HTMLDivElement | null>
  showing: boolean
}) {
  return (
    <div
      data-pane-content=""
      className="relative z-[1] flex min-h-0 flex-1 flex-col overflow-hidden bg-pane-chrome-bg transition-colors duration-150"
      style={chrome.paneContentStyle}
    >
      <PaneHandle pane={pane} />
      {presentation.showTopLevelHeader && (
        <PaneHeader
          pane={pane}
          workspace={chrome.workspace}
          presentation={presentation}
          onTabClick={chrome.handleTabClick}
        />
      )}
      <PaneViews
        pane={pane}
        presentation={presentation}
        workspace={chrome.workspace}
        viewsContainerRef={viewsContainerRef}
        showing={showing}
        isActivePane={chrome.isActivePane}
        dropTargeted={drop.isDragOver || drop.isTabDragOver || !!drop.internalHoverZone}
        onTabClick={chrome.handleTabClick}
      />
    </div>
  )
}

function usePaneContainerState(props: Required<PaneContainerProps>) {
  const chrome = usePaneChrome(props)
  const containerRef = useRef<HTMLDivElement>(null)
  const viewsContainerRef = useRef<HTMLDivElement>(null)
  const drop = usePaneDropHandlers(props.pane.id, containerRef)
  usePaneActivation(props.pane.id, containerRef)
  const presentation = usePanePresentation(props.pane, chrome.sidebarPosition, viewsContainerRef)
  return { chrome, drop, presentation, containerRef, viewsContainerRef }
}

function PaneFrame({
  pane,
  chrome,
  drop,
  containerRef,
  children,
}: {
  pane: PaneGroup
  chrome: ReturnType<typeof usePaneChrome>
  drop: DropState
  containerRef: RefObject<HTMLDivElement | null>
  children: ReactNode
}) {
  return (
    <div
      ref={containerRef}
      data-pane-container
      data-pane-id={pane.id}
      data-view-id={pane.viewId ?? undefined}
      {...{ [PANE_DROP_ATTR]: pane.id }}
      role="presentation"
      className={cn(
        'group/pane relative flex h-full w-full flex-col overflow-hidden',
        isPlainDragOver(drop) && 'ring-2 ring-secondary',
        !drop.internalHoverZone && 'data-[pane-hit]:ring-2 data-[pane-hit]:ring-secondary',
      )}
      onClick={chrome.handlePaneClick}
      {...dragHandlers(drop)}
    >
      {children}
    </div>
  )
}

export function PaneContainer({
  pane,
  position = ROOT_PANE_POSITION,
  showing = true,
}: PaneContainerProps) {
  const { chrome, drop, presentation, containerRef, viewsContainerRef } = usePaneContainerState({
    pane,
    position,
    showing,
  })

  return (
    <ChatHeaderSlotProvider>
      <WorkspaceStoreContext.Provider value={chrome.workspace.chatStore}>
        <PaneFrame pane={pane} chrome={chrome} drop={drop} containerRef={containerRef}>
          <DropOverlays drop={drop} />
          <PaneContent
            pane={pane}
            chrome={chrome}
            drop={drop}
            presentation={presentation}
            viewsContainerRef={viewsContainerRef}
            showing={showing}
          />
          <PaneAccentRing
            position={position}
            sidebarPosition={chrome.sidebarPosition}
            sidebarOpen={chrome.sidebarOpen}
            visible={chrome.showActiveBorder}
          />
        </PaneFrame>
      </WorkspaceStoreContext.Provider>
    </ChatHeaderSlotProvider>
  )
}
