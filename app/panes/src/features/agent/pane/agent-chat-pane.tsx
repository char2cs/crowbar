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
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { cn } from '@/lib/styling/class-names'
import { isPhone } from '@/lib/shell/platform'

function columnClassName({ presentation, splitting }: PaneState['view']): string {
  const touch = isPhone()
  const chatOnly = presentation === CHAT_VIEW
  const edgeToEdge = splitting || chatOnly || touch
  const inset = !touch && (splitting || !chatOnly)
  return cn(
    'agent-chat-pane',
    'mx-auto flex min-h-0 w-full flex-1 flex-col',
    edgeToEdge ? 'max-w-none' : 'max-w-4xl',
    inset && 'px-4 pt-4',
  )
}

export function AgentChatPane(props: AgentChatPaneBodyProps) {
  const state = usePaneState(props)
  const actions = usePaneActions(props, state)
  const thread = useThreadLifecycle(props.hostId, state.shownChatId)
  const touch = isPhone()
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
      <div
        ref={refs.column}
        data-slot="chat-column"
        data-touch={touch || undefined}
        className={columnClassName(view)}
      >
        <PaneSplitArea
          props={props}
          state={state}
          actions={actions}
          signpost={signpost}
          threadBlocked={!!thread}
        />
        <PaneTerminalNotices wsId={props.wsId} state={state} actions={actions} />
      </div>
    </div>
  )
}
