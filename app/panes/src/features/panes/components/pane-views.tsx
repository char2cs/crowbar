import { useRef, useState, type RefObject } from 'react'
import { cn } from '@/lib/styling/class-names'
import TabBar from '@/features/tabs/components/bar/tab-bar'
import {
  SPLIT_DEFAULT_SIZES,
  SPLIT_MIN_HALF_PX,
  SPLIT_MIN_STACKED_PX,
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { buildInnerViewStyle } from '../lib/layout/pane-border'
import { BOTTOM_PANE_ID } from '../lib/pane-constants'
import type { PaneGroup } from '../types/pane/pane-group'
import { PaneSash } from './split/pane-sash'
import { PaneChatView } from './content/pane-chat-view'
import { PaneEditorViewContent } from './editor/pane-editor-view-content'
import { usePaneWorkspace } from '../hooks/view/use-pane-workspace'
import { usePanePresentation, usePhoneIdeCovers } from '../hooks/view/use-pane-presentation'

const TABS = 'tabs'
const STACKED = 'stacked'

type Presentation = ReturnType<typeof usePanePresentation>
type PaneWorkspace = ReturnType<typeof usePaneWorkspace>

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
  const covered = usePhoneIdeCovers()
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
          showing={viewState.showing && !covered}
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

export function PaneViews(props: PaneViewsProps) {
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
