<<<<<<< HEAD:app/panes/src/features/agent/components/agent-chat-pane.tsx
import type { AgentChatPaneBodyProps } from '@/features/agent/components/pane/agent-chat-pane-body-props'
import { PaneSplitArea } from '@/features/agent/components/frame/pane-split-area'
import { PaneTerminalNotices } from '@/features/agent/components/terminal/pane-terminal-notices'
import { CHAT_VIEW } from '@/features/agent/components/state/pane-views'
import { usePaneActions } from '@/features/agent/components/state/use-pane-actions'
import { usePaneSignpost } from '@/features/agent/components/frame/use-pane-signpost'
import { usePaneState } from '@/features/agent/components/state/use-pane-state'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import type { AgentChatPaneBodyProps } from '@/features/agent/components/pane/agent-chat-pane-body-props'
import { PaneSplitArea } from '@/features/agent/components/frame/pane-split-area'
import { PaneTerminalNotices } from '@/features/agent/components/terminal/pane-terminal-notices'
import { CHAT_VIEW } from '@/features/agent/components/state/pane-views'
import { usePaneActions } from '@/features/agent/components/state/use-pane-actions'
import { usePaneSignpost } from '@/features/agent/components/frame/use-pane-signpost'
import { usePaneState } from '@/features/agent/components/state/use-pane-state'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/pane/agent-chat-pane.tsx

export function AgentChatPane(props: AgentChatPaneBodyProps) {
  const state = usePaneState(props)
  const actions = usePaneActions(props, state)
  const signpost = usePaneSignpost(props, state, actions)
  const { view, refs } = state
  const chatOnly = view.presentation === CHAT_VIEW
  return (
    <div
      ref={refs.root}
      role="presentation"
      onMouseDown={actions.focusFromEmptySpace}
      className="flex h-full w-full flex-col"
    >
      <div
        ref={refs.column}
        data-slot="chat-column"
        data-touch={IS_MOBILE || undefined}
        className={cn(
          'agent-chat-pane',
          'mx-auto flex min-h-0 w-full flex-1 flex-col',
          view.splitting || chatOnly ? 'max-w-none' : 'max-w-4xl',
          view.splitting || !chatOnly ? 'px-4 pt-4' : undefined,
        )}
      >
        <PaneSplitArea props={props} state={state} actions={actions} signpost={signpost} />
        <PaneTerminalNotices state={state} actions={actions} />
      </div>
    </div>
  )
}
