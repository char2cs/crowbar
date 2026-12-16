import { DndContext, closestCenter } from '@dnd-kit/core'
import { SortableContext, horizontalListSortingStrategy } from '@dnd-kit/sortable'
import { openBranchReviewForWorkspace } from '@/features/panes/lib/pane-command-actions'
import { BuildReadout } from '@/components/layout/build-readout'
import type { PaneContent } from '@/features/panes/types/pane-content'
import TabBarItem from './tab-bar-item'
import { TabBarContextMenu } from './tab-bar-context-menu'
import { TabCloseConfirm } from './tab-close-confirm'
import { TabDragPreview } from './tab-drag-preview'
import TabNavigationButtons from './tab-navigation-buttons'
import TabAddButton from './tab-add-button'
import SortableEditorTab from './sortable-editor-tab'
import { SplitToggleButton } from './split-toggle-button'
import { BranchReviewShortcutButton } from './branch-review-shortcut-button'
import { ChatTabItem } from './chat-tab-item'
import { PaneTopRow } from './pane-top-row'
import { TabOverflowMenu } from './tab-overflow-menu'
import { useTabBarModel } from '../hooks/use-tab-bar-model'

const READOUT_SLOT = 'relative w-0 shrink-0 self-stretch'

interface TabBarProps {
  paneId?: string
  wsId?: string | null
  onTabClick?: (bufferId: string) => void
  showChatTab?: boolean
}

type TabBarModel = ReturnType<typeof useTabBarModel>

interface ModelProps {
  model: TabBarModel
  paneId?: string
  wsId?: string | null
  showChatTab: boolean
}

function NavigationToggle({ show, model }: { show: boolean; model: TabBarModel }) {
  if (!show) return null
  return <TabNavigationButtons {...model.sidebarControl} />
}

function ReadoutSlot({ show, className }: { show: boolean; className: string }) {
  if (!show) return null
  return (
    <div className={READOUT_SLOT}>
      <BuildReadout className={className} />
    </div>
  )
}

function ScrollerTab({
  buffer,
  index,
  model,
}: {
  buffer: PaneContent
  index: number
  model: TabBarModel
}) {
  const isActive = buffer.id === model.activeBufferId && !model.chatIsSelected
  return (
    <SortableEditorTab id={buffer.id} tabRef={model.getTabRefCallback(index)}>
      <TabBarItem
        buffer={buffer}
        displayName={model.getBufferDisplayName(buffer)}
        index={index}
        isActive={isActive}
        isDraggedTab={buffer.id === model.draggedBufferId}
        onSelect={model.handleTabSelect}
        onDoubleClick={model.handleDoubleClick}
        onContextMenu={model.handleContextMenu}
        onKeyDown={model.handleTabKeyDown}
        handleTabClose={model.closeTab}
        handleTabPin={model.handleTabPin}
      />
    </SortableEditorTab>
  )
}

function TabScroller({ model, paneId, showChatTab }: ModelProps) {
  const chatId = showChatTab ? (model.pane?.chatId ?? null) : null
  return (
    <div
      ref={model.scrollRef}
      data-testid="editor-tab-scroller"
      role="tablist"
      aria-label="Open files"
      data-tauri-drag-region
      onWheel={model.handleWheel}
      className="tab-scrollbar flex min-w-0 flex-1 items-center gap-1.5 overflow-x-auto overflow-y-hidden [overscroll-behavior-x:contain]"
    >
      {chatId && (
        <ChatTabItem
          chatId={chatId}
          isActive={model.chatIsSelected}
          onSelect={model.handleChatTabSelect}
        />
      )}
      {model.sortedBuffers.map((buffer, index) => (
        <ScrollerTab key={buffer.id} buffer={buffer} index={index} model={model} />
      ))}
      {paneId && <TabAddButton isBottomPane={model.isBottomPane} onNewTab={model.onNewTab} />}
    </div>
  )
}

function TabStrip(props: ModelProps) {
  const { model } = props
  return (
    <>
      <SortableContext items={model.sortedBufferIds} strategy={horizontalListSortingStrategy}>
        <TabScroller {...props} />
      </SortableContext>
      <TabOverflowMenu
        scrollRef={model.scrollRef}
        tabs={model.overflowTabs}
        activeId={model.chatIsSelected ? null : model.activeBufferId}
        onSelect={model.handleOverflowSelect}
      />
    </>
  )
}

function TabBarRow(props: ModelProps) {
  const { model, paneId, wsId } = props
  const { pane } = model
  const canShortcut = paneId && pane && !model.isEmptyPane && model.canReview
  return (
    <PaneTopRow
      rowRef={model.tabBarRef}
      paneId={paneId ?? ''}
      isBottomPane={model.isBottomPane}
      isAtLeftEdge={model.isAtLeftEdge}
      isAtTopEdge={model.isAtTopEdge}
      variant={model.chatIsSelected ? 'chat-blur' : 'opaque'}
    >
      {paneId && !model.isEmptyPane && (
        <SplitToggleButton active={pane?.editorOpen ?? false} onToggle={model.handleToggleSplit} />
      )}
      <NavigationToggle show={model.showToggleLeft} model={model} />
      <ReadoutSlot show={model.showReadoutLeft} className="left-2" />
      {model.hasEditorTabs && <TabStrip {...props} />}
      {canShortcut && (
        <BranchReviewShortcutButton
          isBottomPane={model.isBottomPane}
          onOpen={() => openBranchReviewForWorkspace(wsId, paneId)}
        />
      )}
      <ReadoutSlot show={model.showReadoutRight} className="right-2" />
      <NavigationToggle show={model.showToggleRight} model={model} />
    </PaneTopRow>
  )
}

const TabBar = ({
  paneId,
  wsId,
  onTabClick: externalTabClick,
  showChatTab = false,
}: TabBarProps) => {
  const model = useTabBarModel({ paneId, wsId, onTabClick: externalTabClick, showChatTab })
  return (
    <>
      <DndContext
        sensors={model.sensors}
        collisionDetection={closestCenter}
        onDragStart={model.handleDragStart}
        onDragEnd={model.handleDragEnd}
        onDragCancel={model.resetDrag}
      >
        <TabBarRow model={model} paneId={paneId} wsId={wsId} showChatTab={showChatTab} />
        <TabDragPreview buffer={model.draggedBuffer} />
      </DndContext>
      <TabBarContextMenu
        menu={model.contextMenu}
        paneId={paneId}
        wsId={wsId}
        onClose={model.closeContextMenu}
        onPin={model.handleTabPin}
        onCloseTab={model.handleContextMenuCloseTab}
      />
      <TabCloseConfirm paneId={paneId} />
      <div role="status" aria-live="polite" aria-atomic="true" className="sr-only">
        {model.srAnnouncement}
      </div>
    </>
  )
}

export default TabBar
