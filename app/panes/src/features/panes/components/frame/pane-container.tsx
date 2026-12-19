import { useCallback, useMemo, useRef, useState, type ReactNode, type RefObject } from 'react'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useSettingsStore } from '@/features/settings/store'
import { buildInnerViewStyle, buildPaneContentStyle } from '../../lib/layout/pane-border'
import { useSidebarOptional } from '@/components/ui/sidebar/sidebar-context'
import { cn } from '@/lib/styling/class-names'
import { ROOT_PANE_POSITION, type PanePosition } from '../../types/pane/pane-position'
import TabBar from '@/features/tabs/components/bar/tab-bar'
import { ChatOnlyPaneHeader } from '@/features/tabs/components/header/chat-only-pane-header'
import { BOTTOM_PANE_ID } from '../../constants/pane'
import {
  useIsActivePane,
  usePaneActions,
  useVisiblePaneCount,
} from '@/features/workspace/stores/hooks/use-pane-store'
import type { PaneGroup } from '../../types/pane/pane-group'
import { PANE_DROP_ATTR } from '@/components/sidebar/drag/sidebar-drag-hover'
import { SplitDropOverlay } from '../split/split-drop-overlay'
import { PaneSash } from '../split/pane-sash'
import { PaneAccentRing } from './pane-accent-ring'
<<<<<<< HEAD:app/panes/src/features/panes/components/frame/pane-container.tsx
import { PaneHandle } from '../split/pane-handle'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import { PaneChatView } from '../content/pane-chat-view'
import { PaneEditorViewContent } from '../editor/pane-editor-view-content'
=======
import { PaneHandle } from './pane-handle'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'
import { PaneChatView } from './pane-chat-view'
import { PaneEditorViewContent } from './pane-editor-view-content'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/panes/components/pane-container.tsx
import {
  SPLIT_DEFAULT_SIZES,
  SPLIT_MIN_HALF_PX,
  SPLIT_MIN_STACKED_PX,
<<<<<<< HEAD:app/panes/src/features/panes/components/frame/pane-container.tsx
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { usePaneWorkspace } from '../../hooks/view/use-pane-workspace'
import { usePaneDropHandlers } from '../../hooks/input/use-pane-drop-handlers'
import { usePanePresentation } from '../../hooks/view/use-pane-presentation'
import { usePaneActivation } from '../../hooks/input/use-pane-activation'
=======
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { usePaneWorkspace } from '../hooks/use-pane-workspace'
import { usePaneDropHandlers } from '../hooks/use-pane-drop-handlers'
import { usePanePresentation } from '../hooks/use-pane-presentation'
import { usePaneActivation } from '../hooks/use-pane-activation'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/panes/components/pane-container.tsx

const TABS = 'tabs'
const STACKED = 'stacked'

type Presentation = ReturnType<typeof usePanePresentation>
type DropState = ReturnType<typeof usePaneDropHandlers>
type PaneWorkspace = ReturnType<typeof usePaneWorkspace>

interface PaneContainerProps {
  pane: PaneGroup
  position?: PanePosition
  showing?: boolean
}

interface PaneViewsProps {
  pane: PaneGroup
  presentation: Presentation
  workspace: PaneWorkspace
  viewsContainerRef: RefObject<HTMLDivElement | null>
  showing: boolean
  isActivePane: boolean
  dropTargeted: boolean
  onTabClick: (tabId: string) => void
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

function ChatEditorSash({
  presentation,
  splitSizes,
  onSplitChange,
  refs,
}: {
  presentation: Presentation
  splitSizes: [number, number]
  onSplitChange: (sizes: [number, number]) => void
  refs: {
    container: RefObject<HTMLDivElement | null>
    chat: RefObject<HTMLDivElement | null>
    editor: RefObject<HTMLDivElement | null>
  }
}) {
  const { chatIsFirst } = presentation
  const stacked = presentation.presentation === STACKED
  const commit = (sizes: [number, number]) =>
    onSplitChange(chatIsFirst ? sizes : [sizes[1], sizes[0]])
  return (
    <PaneSash
      direction={stacked ? 'vertical' : 'horizontal'}
      sizes={chatIsFirst ? splitSizes : [splitSizes[1], splitSizes[0]]}
      containerRef={refs.container}
      firstPaneRef={chatIsFirst ? refs.chat : refs.editor}
      secondPaneRef={chatIsFirst ? refs.editor : refs.chat}
      onResizeCommit={commit}
      minPx={stacked ? SPLIT_MIN_STACKED_PX : SPLIT_MIN_HALF_PX}
    />
  )
}

function PaneChatSlot({
  pane,
  presentation,
  workspace,
  viewState,
  basis,
  chatRef,
}: {
  pane: PaneGroup
  presentation: Presentation
  workspace: PaneWorkspace
  viewState: { showing: boolean; isActivePane: boolean }
  basis: number | null
  chatRef: RefObject<HTMLDivElement | null>
}) {
  const { chatFillsPane, chatViewHidden, chatVisibleAlongsideEditor } = presentation
  if (!pane.chatId) return null
  return (
    <PaneChatView
      ref={chatRef}
      paneId={pane.id}
      chatId={pane.chatId}
      runnerId={pane.runnerId ?? ''}
      wsId={workspace.wsId}
      chatWsId={workspace.chatWsId}
      chatStore={workspace.chatStore}
      hidden={chatViewHidden}
      basis={basis}
      alongsideEditor={chatVisibleAlongsideEditor}
      chatFillsPane={chatFillsPane}
      isBottomPane={pane.id === BOTTOM_PANE_ID}
      isActivePane={viewState.isActivePane}
      isVisible={viewState.showing && !chatViewHidden}
    />
  )
}

function PaneEditorSlot({
  pane,
  presentation,
  workspace,
  viewState,
  flexBasis,
  editorRef,
  dropTargeted,
  onTabClick,
}: {
  pane: PaneGroup
  presentation: Presentation
  workspace: PaneWorkspace
  viewState: { showing: boolean; isActivePane: boolean }
  flexBasis: number | null
  editorRef: RefObject<HTMLDivElement | null>
  dropTargeted: boolean
  onTabClick: (tabId: string) => void
}) {
  const { editorViewHidden, chatVisibleAlongsideEditor } = presentation
  const sizing = flexBasis === null ? undefined : { flexBasis: `${flexBasis}%` }
  const border = chatVisibleAlongsideEditor
    ? buildInnerViewStyle(presentation.editorFacingChatEdge)
    : undefined
  return (
    <div
      ref={editorRef}
      data-editor-view=""
      hidden={editorViewHidden}
      className={cn(
        'relative flex min-h-0 flex-col overflow-hidden bg-pane-background',
        flexBasis === null ? 'w-full flex-1' : 'shrink grow-0',
      )}
      style={{ ...sizing, ...border }}
    >
      {chatVisibleAlongsideEditor && (
        <TabBar paneId={pane.id} wsId={workspace.chatWsId} onTabClick={onTabClick} />
      )}
      <div className="relative min-h-0 flex-1 overflow-hidden">
        <PaneEditorViewContent
          paneId={pane.id}
          wsId={workspace.chatWsId}
          editorTabIds={pane.editorTabIds}
          activeEditorTabId={pane.activeEditorTabId}
          editorViewHidden={editorViewHidden}
          isActivePane={viewState.isActivePane}
          showing={viewState.showing}
          dropTargeted={dropTargeted}
        />
      </div>
    </div>
  )
}

function useSplitState() {
  const [splitSizes, setSplitSizes] = useState<[number, number]>(SPLIT_DEFAULT_SIZES)
  const chatRef = useRef<HTMLDivElement>(null)
  const editorRef = useRef<HTMLDivElement>(null)
  return { splitSizes, setSplitSizes, chatRef, editorRef }
}

function viewNodes(props: PaneViewsProps, split: ReturnType<typeof useSplitState>) {
  const { pane, presentation, workspace, showing, isActivePane } = props
  const slot = { pane, presentation, workspace, viewState: { showing, isActivePane } }
  const isSplit = Boolean(pane.chatId) && presentation.presentation !== TABS
  const showSash = isSplit && !presentation.chatFillsPane
  const refs = { container: props.viewsContainerRef, chat: split.chatRef, editor: split.editorRef }
  return {
    chat: (
      <PaneChatSlot
        key="chat-view"
        {...slot}
        basis={showSash ? split.splitSizes[0] : null}
        chatRef={split.chatRef}
      />
    ),
    sash: showSash && (
      <ChatEditorSash
        key="chat-editor-sash"
        presentation={presentation}
        splitSizes={split.splitSizes}
        onSplitChange={split.setSplitSizes}
        refs={refs}
      />
    ),
    editor: (
      <PaneEditorSlot
        key="editor-view"
        {...slot}
        flexBasis={isSplit ? split.splitSizes[1] : null}
        editorRef={split.editorRef}
        dropTargeted={props.dropTargeted}
        onTabClick={props.onTabClick}
      />
    ),
  }
}

function PaneViews(props: PaneViewsProps) {
  const split = useSplitState()
  const { presentation, viewsContainerRef } = props
  const nodes = viewNodes(props, split)
  const [first, second] = presentation.chatIsFirst
    ? [nodes.chat, nodes.editor]
    : [nodes.editor, nodes.chat]

  return (
    <div
      ref={viewsContainerRef}
      className={cn(
        'relative flex min-h-0 flex-1 overflow-hidden',
        presentation.isStacked && 'flex-col',
      )}
    >
      {first}
      {nodes.sash}
      {second}
    </div>
  )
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
