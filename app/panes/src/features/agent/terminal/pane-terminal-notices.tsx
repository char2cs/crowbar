import { TrashIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { AgentReturnToChatNotice } from '@/features/agent/terminal/agent-return-to-chat-notice'
import type { PaneActions } from '@/features/agent/pane/state/pane-actions'
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { CHAT_VIEW, TERMINAL_VIEW } from '@/features/agent/pane/state/pane-views'
import { removeQueued } from '@/features/agent/stores/sending/take-back/take-back'

interface PaneTerminalNoticesProps {
  wsId: string
  state: PaneState
  actions: PaneActions
}

function QueuedPrompts({ wsId, state, actions }: PaneTerminalNoticesProps) {
  const { queue, waitingCount } = state.prompts
  const cancel = () => {
    for (const message of queue) void removeQueued(wsId, state.shownChatId, message.requestId)
  }
  return (
    <div className="flex items-center justify-between gap-3 border-t py-2 text-muted-foreground text-xs">
      <span>
        {waitingCount} {waitingCount === 1 ? 'prompt' : 'prompts'} pending in Chat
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
        {queue.length > 0 && (
          <Button
            size="icon-xs"
            variant="ghost"
            aria-label="Cancel unsent prompts"
            tooltip="Cancel unsent prompts"
            onClick={cancel}
          >
            <TrashIcon />
          </Button>
        )}
      </div>
    </div>
  )
}

export function PaneTerminalNotices({ wsId, state, actions }: PaneTerminalNoticesProps) {
  const { view, prompts } = state
  if (view.presentation !== TERMINAL_VIEW) return null
  return (
    <>
      {view.returnOffered && (
        <AgentReturnToChatNotice
          onReturn={() => actions.escort.chooseSurface(CHAT_VIEW)}
          onDismiss={() => view.setReturnOffered(false)}
        />
      )}
      {prompts.waitingCount > 0 && <QueuedPrompts wsId={wsId} state={state} actions={actions} />}
    </>
  )
}
