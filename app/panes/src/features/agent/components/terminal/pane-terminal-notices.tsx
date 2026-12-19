import { TrashIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/components/pane-terminal-notices.tsx
import { Button } from '@/components/ui/button/button'
import { AgentReturnToChatNotice } from '@/features/agent/components/terminal/agent-return-to-chat-notice'
import type { PaneActions } from '@/features/agent/components/state/pane-actions'
import type { PaneState } from '@/features/agent/components/state/pane-state'
import { CHAT_VIEW, TERMINAL_VIEW } from '@/features/agent/components/state/pane-views'
import { discardUnsent } from '@/features/agent/stores/outbox/chat-outbox'
=======
import { Button } from '@/components/ui/button/button'
import { AgentReturnToChatNotice } from '@/features/agent/components/terminal/agent-return-to-chat-notice'
import type { PaneActions } from '@/features/agent/components/state/pane-actions'
import type { PaneState } from '@/features/agent/components/state/pane-state'
import { CHAT_VIEW, TERMINAL_VIEW } from '@/features/agent/components/state/pane-views'
import { discardUnsent } from '@/features/agent/stores/outbox/chat-outbox'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/terminal/pane-terminal-notices.tsx

interface PaneTerminalNoticesProps {
  state: PaneState
  actions: PaneActions
}

function QueuedPrompts({ state, actions }: PaneTerminalNoticesProps) {
  const { queuedPromptCount, cancelablePromptCount } = state.outbox
  return (
    <div className="flex items-center justify-between gap-3 border-t py-2 text-muted-foreground text-xs">
      <span>
        {queuedPromptCount} {queuedPromptCount === 1 ? 'prompt' : 'prompts'} pending in Chat
      </span>
      <div className="flex items-center gap-1">
        <Button
          pill
          size="xs"
          variant="ghost"
          onClick={() => actions.escort.chooseSurface(CHAT_VIEW)}
        >
          Return to Chat
        </Button>
        {cancelablePromptCount > 0 && (
          <Button
            size="icon-xs"
            variant="ghost"
            aria-label="Cancel unsent prompts"
            tooltip="Cancel unsent prompts"
            onClick={() => discardUnsent(state.shownChatId)}
          >
            <TrashIcon />
          </Button>
        )}
      </div>
    </div>
  )
}

export function PaneTerminalNotices({ state, actions }: PaneTerminalNoticesProps) {
  const { view, outbox } = state
  if (view.presentation !== TERMINAL_VIEW) return null
  return (
    <>
      {view.returnOffered && (
        <AgentReturnToChatNotice
          onReturn={() => actions.escort.chooseSurface(CHAT_VIEW)}
          onDismiss={() => view.setReturnOffered(false)}
        />
      )}
      {outbox.queuedPromptCount > 0 && <QueuedPrompts state={state} actions={actions} />}
    </>
  )
}
