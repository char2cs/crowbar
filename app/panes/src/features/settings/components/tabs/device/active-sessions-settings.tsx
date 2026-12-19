import { Skull } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/device/active-sessions-settings.tsx
import { cn } from '@/lib/styling/class-names'
import { Button } from '@/components/ui/button/button'
import { confirmAndKillAgent } from '@/features/agent/lib/chat/kill-agent'
import { useChatPlace } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { useActiveSessionList, viewersLabel } from '@/core/entities/selection/active-sessions'
import { type ActiveSession } from '@/core/entities/selection/active-session'
import { entityKey } from '@/core/stream/scope/host-scope'
=======
import { cn } from '@/lib/styling/class-names'
import { Button } from '@/components/ui/button/button'
import { confirmAndKillAgent } from '@/features/agent/lib/chat/kill-agent'
import { useChatPlace } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { useActiveSessionList, viewersLabel } from '@/core/entities/selection/active-sessions'
import { type ActiveSession } from '@/core/entities/selection/active-session'
import { entityKey } from '@/core/stream/scope/host-scope'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/active-sessions-settings.tsx

const SHORT_ID_LENGTH = 8
const SECONDARY = 'ui-font ui-text-sm truncate text-muted-foreground'

function SessionRow({ session }: { session: ActiveSession }) {
  const { route } = useChatPlace(session.chatId)
  const where = route ? route.name : session.chatId.slice(0, SHORT_ID_LENGTH)
  return (
    <div
      data-testid="active-session-row"
      className="flex items-center gap-3 rounded-lg px-1 py-2 transition-colors hover:bg-muted/50"
    >
      <div className="min-w-0 flex-1">
        <div className="ui-font ui-text-sm truncate text-foreground">{session.title}</div>
        <div className={cn(SECONDARY, 'font-mono')}>{where}</div>
        <div className={SECONDARY}>{viewersLabel(session.viewers)}</div>
      </div>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        aria-label={`Kill the agent on ${session.title}`}
        className="text-muted-foreground hover:text-destructive"
        onClick={() => void confirmAndKillAgent(session)}
      >
        <Skull />
        Kill
      </Button>
    </div>
  )
}

function SessionList({ sessions }: { sessions: ActiveSession[] }) {
  if (sessions.length === 0)
    return <p className="ui-font ui-text-sm px-1 text-muted-foreground">No agents are running.</p>
  return (
    <div className="space-y-1">
      {sessions.map((session) => (
        <SessionRow key={entityKey(session.hostId, session.chatId)} session={session} />
      ))}
    </div>
  )
}

export function ActiveSessionsSettings() {
  const sessions = useActiveSessionList()

  return (
    <div className="space-y-4">
      <div className="mb-2 px-1 py-1.5">
        <h3 className="font-heading text-[32px] text-foreground">Active sessions</h3>
        <p className="ui-font ui-text-sm text-muted-foreground">
          Closing a chat only detaches from it; its agent keeps running. Kill one here to end it.
        </p>
      </div>

      <SessionList sessions={sessions} />
    </div>
  )
}
