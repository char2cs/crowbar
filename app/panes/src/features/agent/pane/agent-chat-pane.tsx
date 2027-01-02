import { ChatColumn } from '@/features/agent/chat/chat-column'
import type { AgentChatPaneBodyProps } from '@/features/agent/pane/agent-chat-pane-body-props'
import { PaneSplitArea } from '@/features/agent/pane/frame/pane-split-area'
import { PaneTerminalNotices } from '@/features/agent/terminal/pane-terminal-notices'
import { usePaneActions } from '@/features/agent/pane/state/use-pane-actions'
import { usePaneSignpost } from '@/features/agent/pane/frame/use-pane-signpost'
import {
  useThreadDeleting,
  useThreadLifecycle,
} from '@/features/agent/pane/frame/use-thread-lifecycle'
import { usePaneState } from '@/features/agent/pane/state/use-pane-state'

export function AgentChatPane(props: AgentChatPaneBodyProps) {
  const state = usePaneState(props)
  const actions = usePaneActions(props, state)
  const thread = useThreadLifecycle(props.hostId, state.shownChatId)
  const deleting = useThreadDeleting(state.shownChatId)
  const signpost = usePaneSignpost(props, state, actions, thread)
  const { view, refs } = state
  return (
    <div
      ref={refs.root}
      role="presentation"
      hidden={deleting}
      onMouseDown={actions.focusFromEmptySpace}
      className="flex h-full w-full flex-col"
    >
      <ChatColumn ref={refs.column} view={view}>
        <PaneSplitArea
          props={props}
          state={state}
          actions={actions}
          signpost={signpost}
          threadBlocked={!!thread}
        />
        <PaneTerminalNotices wsId={props.wsId} state={state} actions={actions} />
      </ChatColumn>
    </div>
  )
}
