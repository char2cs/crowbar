import { Button } from '@/components/ui/button/button'

interface AgentReturnToChatNoticeProps {
  onReturn: () => void
  onDismiss: () => void
}

export function AgentReturnToChatNotice({ onReturn, onDismiss }: AgentReturnToChatNoticeProps) {
  return (
    <div
      className="flex items-center justify-between gap-3 border-t py-2 text-muted-foreground text-xs"
      role="status"
      data-testid="agent-return-to-chat"
    >
      <span>The agent is no longer waiting on you here.</span>
      <div className="flex items-center gap-1">
        <Button pill size="xs" variant="ghost" onClick={onReturn}>
          Return to Chat
        </Button>
        <Button pill size="xs" variant="ghost" onClick={onDismiss}>
          Dismiss
        </Button>
      </div>
    </div>
  )
}
