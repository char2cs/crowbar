import { useCallback } from 'react'
import type { KeyboardEvent, MouseEvent } from 'react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

const MIDDLE_BUTTON = 1

interface TabItemHandlerInput {
  buffer: PaneContent
  index: number
  onSelect?: (buffer: PaneContent) => void
  onDoubleClick: (e: MouseEvent, buffer: PaneContent) => void
  onContextMenu: (e: MouseEvent, buffer: PaneContent) => void
  onKeyDown: (e: KeyboardEvent, index: number) => void
  onClose: (id: string) => void
}

export function useTabItemHandlers({
  buffer,
  index,
  onSelect,
  onDoubleClick,
  onContextMenu,
  onKeyDown,
  onClose,
}: TabItemHandlerInput) {
  const onClick = useCallback(() => onSelect?.(buffer), [onSelect, buffer])
  const onDoubleClickTab = useCallback(
    (e: MouseEvent) => onDoubleClick(e, buffer),
    [onDoubleClick, buffer],
  )
  const onContextMenuTab = useCallback(
    (e: MouseEvent) => onContextMenu(e, buffer),
    [onContextMenu, buffer],
  )
  const onKeyDownTab = useCallback((e: KeyboardEvent) => onKeyDown(e, index), [onKeyDown, index])
  const onAuxClick = useCallback(
    (e: MouseEvent) => {
      if (e.button === MIDDLE_BUTTON) onClose(buffer.id)
    },
    [onClose, buffer.id],
  )
  return {
    onClick,
    onDoubleClick: onDoubleClickTab,
    onContextMenu: onContextMenuTab,
    onKeyDown: onKeyDownTab,
    onAuxClick,
  }
}
