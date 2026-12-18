import { memo } from 'react'
import type { RefCallback } from 'react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { sidebarSurfaceOf } from '@/features/panes/lib/chat/sidebar-surface'
import { sameRenderedBuffer } from '../../lib/same-rendered-buffer'
import { useTabItemHandlers } from '../../hooks/tab/use-tab-item-handlers'
import { TabCloseButton } from '../control/tab-close-button'
import { TabWithTooltip } from '../tab/tab-with-tooltip'

interface TabBarItemProps {
  buffer: PaneContent
  displayName: string
  index: number
  isActive: boolean
  isDraggedTab: boolean
  showDropIndicatorBefore?: boolean
  tabRef?: RefCallback<HTMLDivElement>
  onSelect?: (buffer: PaneContent) => void
  onMouseDown?: (e: React.MouseEvent) => void
  onDoubleClick: (e: React.MouseEvent, buffer: PaneContent) => void
  onContextMenu: (e: React.MouseEvent, buffer: PaneContent) => void
  onKeyDown: (e: React.KeyboardEvent, index: number) => void
  handleTabClose: (id: string) => void
  handleTabPin: (id: string) => void
}

const TabBarItem = memo(function TabBarItem({
  buffer,
  displayName,
  index,
  isActive,
  isDraggedTab,
  showDropIndicatorBefore = false,
  tabRef,
  onSelect,
  onMouseDown,
  onDoubleClick,
  onContextMenu,
  onKeyDown,
  handleTabClose,
  handleTabPin,
}: TabBarItemProps) {
  const handlers = useTabItemHandlers({
    buffer,
    index,
    onSelect,
    onDoubleClick,
    onContextMenu,
    onKeyDown,
    onClose: handleTabClose,
  })

  return (
    <div
      ref={tabRef}
      data-sidebar-surface={sidebarSurfaceOf(buffer.type)}
      className="group/tab relative max-w-[200px]"
    >
      {showDropIndicatorBefore && (
        <div className="drop-indicator absolute top-1 bottom-1 left-0 z-20 w-0.5 bg-secondary" />
      )}
      <TabWithTooltip
        buffer={buffer}
        displayName={displayName}
        isActive={isActive}
        isDraggedTab={isDraggedTab}
        onMouseDown={onMouseDown}
        {...handlers}
      />
      {!buffer.isUncloseable && (
        <TabCloseButton
          bufferId={buffer.id}
          isPinned={buffer.isPinned}
          isActive={isActive}
          onClose={handleTabClose}
          onUnpin={handleTabPin}
        />
      )}
    </div>
  )
}, arePropsEqual)

function arePropsEqual(prev: TabBarItemProps, next: TabBarItemProps): boolean {
  return (
    prev.displayName === next.displayName &&
    prev.index === next.index &&
    prev.isActive === next.isActive &&
    prev.isDraggedTab === next.isDraggedTab &&
    prev.showDropIndicatorBefore === next.showDropIndicatorBefore &&
    prev.tabRef === next.tabRef &&
    prev.onSelect === next.onSelect &&
    prev.onMouseDown === next.onMouseDown &&
    prev.onDoubleClick === next.onDoubleClick &&
    prev.onContextMenu === next.onContextMenu &&
    prev.onKeyDown === next.onKeyDown &&
    prev.handleTabClose === next.handleTabClose &&
    prev.handleTabPin === next.handleTabPin &&
    sameRenderedBuffer(prev.buffer, next.buffer)
  )
}

export default TabBarItem
