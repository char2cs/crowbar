import {
  lazy,
  Suspense,
  useLayoutEffect,
  useState,
  type ComponentProps,
  type ContextType,
  type Ref,
} from 'react'
import {
  loadedAgentChatPane,
  preloadAgentChatPane,
} from '@/features/panes/lib/chat/chat-surface-loader'
import { PushedThreadNotices } from '@/features/agent/transcript/thread-notices/pushed-thread-notices'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'
import { sidebarSurfaceRoot } from '@/features/panes/lib/chat/sidebar-surface'
import { ChatColumnHeader } from '@/features/tabs/components/header/chat-column-header'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { cn } from '@/lib/styling/class-names'

const LazyAgentChatPane = lazy(() => preloadAgentChatPane().then((pane) => ({ default: pane })))

interface PaneChatViewProps {
  ref: Ref<HTMLDivElement>
  paneId: string
  chatId: string
  runnerId: string
  wsId: string
  chatWsId: string | null
  chatStore: ContextType<typeof WorkspaceStoreContext>
  hidden: boolean
  basis: number | null
  alongsideEditor: boolean
  chatFillsPane: boolean
  isBottomPane: boolean
  isActivePane: boolean
  isVisible: boolean
}

type SurfaceComponent =
  typeof LazyAgentChatPane | NonNullable<ReturnType<typeof loadedAgentChatPane>>

function NotedSurface({
  Surface,
  ...shown
}: ComponentProps<SurfaceComponent> & { Surface: SurfaceComponent }) {
  return (
    <PushedThreadNotices chatId={shown.chatId} runnerId={shown.runnerId}>
      <Suspense fallback={null}>
        <Surface {...shown} />
      </Suspense>
    </PushedThreadNotices>
  )
}

export function PaneChatView({
  ref,
  paneId,
  chatId,
  runnerId,
  wsId,
  chatWsId,
  chatStore,
  hidden,
  basis,
  alongsideEditor,
  chatFillsPane,
  isBottomPane,
  isActivePane,
  isVisible,
}: PaneChatViewProps) {
  const [Surface] = useState(() => loadedAgentChatPane() ?? LazyAgentChatPane)
  useLayoutEffect(() => {
    pendingChatSurfaces.getState().begin(paneId)
    return () => pendingChatSurfaces.getState().end(paneId)
  }, [paneId])
  return (
    <div
      ref={ref}
      data-chat-view=""
      {...sidebarSurfaceRoot('chats')}
      hidden={hidden}
      className={cn(
        'relative flex min-h-0 min-w-0 flex-col overflow-hidden outline-none',
        basis === null ? 'h-full w-full flex-1' : 'shrink grow-0',
      )}
      style={basis === null ? undefined : { flexBasis: `${basis}%` }}
    >
      <WorkspaceStoreContext.Provider value={chatStore}>
        {alongsideEditor && (
          <ChatColumnHeader chatId={chatId} wsId={chatWsId} isBottomPane={isBottomPane} />
        )}
        <div className="relative min-h-0 flex-1 overflow-hidden">
          <NotedSurface
            Surface={Surface}
            chatId={chatId}
            runnerId={runnerId}
            wsId={wsId}
            paneId={paneId}
            isActivePane={isActivePane}
            belowOverlayHeader={chatFillsPane || alongsideEditor}
            isVisible={isVisible}
          />
        </div>
      </WorkspaceStoreContext.Provider>
    </div>
  )
}
