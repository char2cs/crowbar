import type { AgentChatPaneBodyProps } from '@/features/agent/pane/agent-chat-pane-body-props'
import { PaneSplitArea } from '@/features/agent/pane/frame/pane-split-area'
import { PaneTerminalNotices } from '@/features/agent/terminal/pane-terminal-notices'
import { CHAT_VIEW } from '@/features/agent/pane/state/pane-views'
import { usePaneActions } from '@/features/agent/pane/state/use-pane-actions'
import { usePaneSignpost } from '@/features/agent/pane/frame/use-pane-signpost'
import {
  useThreadDeleting,
  useThreadLifecycle,
} from '@/features/agent/pane/frame/use-thread-lifecycle'
import { usePaneState } from '@/features/agent/pane/state/use-pane-state'
import { cn } from '@/lib/styling/class-names'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'

export function AgentChatPane(props: AgentChatPaneBodyProps) {
  const state = usePaneState(props)
  const actions = usePaneActions(props, state)
  const thread = useThreadLifecycle(props.hostId, state.shownChatId)
  const touch = useCoarsePointer()
  const deleting = useThreadDeleting(state.shownChatId)
  const signpost = usePaneSignpost(props, state, actions, thread)
  const { view, refs } = state
  const chatOnly = view.presentation === CHAT_VIEW
  return (
    <div
      ref={refs.root}
      role="presentation"
      hidden={deleting}
      onMouseDown={actions.focusFromEmptySpace}
      className="flex h-full w-full flex-col"
    >
      <div
        ref={refs.column}
        data-slot="chat-column"
        data-touch={touch || undefined}
        className={cn(
          'agent-chat-pane',
          'mx-auto flex min-h-0 w-full flex-1 flex-col',
          view.splitting || chatOnly ? 'max-w-none' : 'max-w-4xl',
          view.splitting || !chatOnly ? 'px-4 pt-4' : undefined,
        )}
      >
        <PaneSplitArea
          props={props}
          state={state}
          actions={actions}
          signpost={signpost}
          threadBlocked={!!thread}
        />
        <PaneTerminalNotices state={state} actions={actions} />
      </div>
    </div>
  )
}
