import { useRef, type ComponentProps, type ReactNode } from 'react'
import { useStore } from 'zustand'
import { ArrowsOutSimpleIcon, DotsSixVerticalIcon, XIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'
import { DragGhost } from '@/components/layout/drag-ghost/drag-ghost'
import { DropIndicator } from '@/components/layout/drop-indicator/drop-indicator'
import { useSidebarDrag } from '@/components/sidebar/drag-session/use-sidebar-drag'
import { FALLBACK_TAB_PX } from '@/components/sidebar/view-tab/tab-strip-drag'
import {
  performRecentsDrop,
  performSidebarPaneDrop,
} from '@/components/sidebar/drop/pane-drop-actions'
import { closeRecentChat } from '@/components/sidebar/recents/recents-actions'
import { recentsRowOf } from '@/components/sidebar/recents/recents-row-registry'
import { useMemberRow } from '@/components/sidebar/recents/recents-view-row'
import { ViewTabPreview } from '@/components/sidebar/view-tab/view-tab-preview'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { viewMembers } from '@/features/panes/lib/view/view-state'
import { usePaneChatWorkspaceId } from '@/features/panes/hooks/view/use-pane-workspace'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
export function PaneHandle({ pane }: { pane: PaneGroup }) {
  const inSplit = useStore(
    windowPaneStore,
    (s) => !!pane.viewId && viewMembers(s, pane.viewId).length > 1,
  )
  const workspaceId = usePaneChatWorkspaceId(pane)
  if (!inSplit || !pane.chatId) return null
  return <PaneHandleBody paneId={pane.id} chatId={pane.chatId} workspaceId={workspaceId} />
}

const HANDLE_CLASS =
  'pointer-events-none absolute left-1/2 top-0 z-30 flex -translate-x-1/2 items-center gap-[9px] rounded-b-md bg-primary px-[7.5px] pb-[4px] pt-[5px] text-primary-foreground opacity-0 shadow-[0_0_5px_1px_rgba(0,0,0,0.1)] transition-opacity group-hover/pane:pointer-events-auto group-hover/pane:opacity-100 focus-within:pointer-events-auto focus-within:opacity-100'
const BUTTON_CLASS =
  'size-3! min-h-0! min-w-0! border-0! p-0! text-primary-foreground hover:bg-transparent hover:text-primary-foreground'
const GLYPH_SIZE = 10
const CLOSE_GLYPH_SIZE = 8

type DragState = ReturnType<typeof useSidebarDrag>

interface HandleButtonProps extends Pick<
  ComponentProps<typeof Button>,
  'onClick' | 'onPointerDown' | 'className'
> {
  label: string
  children: ReactNode
}

function HandleButton({ label, className, children, ...handlers }: HandleButtonProps) {
  return (
    <Button
      variant="ghost"
      size="icon-xs"
      aria-label={label}
      tooltip={label}
      tooltipSide="bottom"
      className={cn(BUTTON_CLASS, className)}
      {...handlers}
    >
      {children}
    </Button>
  )
}

function subjectsOf(id: string, row: SidebarRow): SidebarRow[] {
  const other = id === row.id ? row : recentsRowOf(id)
  return other ? [other] : []
}

function useHandleDrag(row: SidebarRow): DragState {
  const scrollRef = useRef<HTMLElement | null>(null)
  return useSidebarDrag({
    scrollRef,
    subjectsFor: (id) => subjectsOf(id, row),
    strip: () => document.querySelector<HTMLElement>('[data-view-tab-strip]'),
    onDrop: performRecentsDrop,
    onPaneDrop: performSidebarPaneDrop,
  })
}

function ghostWidthOf(rows: NonNullable<DragState['ghostRows']>): number {
  return rows.nodes.length === 0 ? rows.width : FALLBACK_TAB_PX
}

function PaneHandleBody({
  paneId,
  chatId,
  workspaceId,
}: {
  paneId: string
  chatId: string
  workspaceId: string | null | undefined
}) {
  const row = useMemberRow(chatId, workspaceId ?? '')
  const drag = useHandleDrag(row)

  return (
    <div data-testid="pane-handle" className={HANDLE_CLASS}>
      <HandleButton
        label="Drag this chat"
        className="cursor-grab touch-none"
        onPointerDown={(e) => drag.onPointerDownDrag(row, e)}
      >
        <DotsSixVerticalIcon size={GLYPH_SIZE} className="rotate-90" />
      </HandleButton>
      <HandleButton
        label="Open in its own tab"
        onClick={() => windowPaneStore.getState().paneActions.detachPane(paneId)}
      >
        <ArrowsOutSimpleIcon size={GLYPH_SIZE} />
      </HandleButton>
      <HandleButton label="Close this chat" onClick={() => closeRecentChat(chatId)}>
        <XIcon size={CLOSE_GLYPH_SIZE} />
      </HandleButton>
      {drag.dragging && <DropIndicator ref={drag.attachDropLine} />}
      {drag.ghostRows && (
        <DragGhost ref={drag.ghostRef} origin={drag.ghostOrigin}>
          <ViewTabPreview row={row} width={ghostWidthOf(drag.ghostRows)} />
        </DragGhost>
      )}
    </div>
  )
}
