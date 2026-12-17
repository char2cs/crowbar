import type { AgentProvider } from '@/features/agent/api/agent-providers-api'
import type { PlanItem } from '@/features/agent/api/chat-rows'
import { PlanTray } from '@/features/agent/trays/plan-tray'
import { QueuedTray } from '@/features/agent/trays/queued-tray'
import { SendFailureTray } from '@/features/agent/trays/send-failure-tray'
import { ResolvedTray } from '@/features/agent/trays/resolved-tray'
import { FailureNotice } from '@/features/agent/transcript/rows/failure-notice'
import { TurnFailureTray, useNewestStop } from '@/features/agent/trays/turn-failure-tray'
import { useTopTray } from '@/features/agent/trays/use-top-tray'
import type { FailureActions } from '@/features/agent/transcript/lib/marker-failure'

interface TopTrayProps {
  chatId: string
  plan: PlanItem[] | undefined
  providers: AgentProvider[]
  actions: FailureActions
  onEdit: (text: string) => void
  offline?: boolean
}

export function TopTray({ chatId, plan, providers, actions, onEdit, offline }: TopTrayProps) {
  const { steps, queued, failed, resolved } = useTopTray(chatId, plan)
  const stop = useNewestStop(chatId)
  const idle =
    !offline && !failed && !stop && !steps && queued.length === 0 && resolved.length === 0
  if (idle) return null
  return (
    <div className="tray-top" data-testid="agent-top-tray">
      {offline && (
        <FailureNotice
          tone="warn"
          headline="You are offline"
          hint="You can keep typing. Sending is paused until this host is reachable again."
          headlineTestId="agent-offline-notice"
        />
      )}
      {stop && (
        <TurnFailureTray chatId={chatId} item={stop} providers={providers} actions={actions} />
      )}
      <SendFailureTray chatId={chatId} item={failed} onEdit={onEdit} />
      <PlanTray plan={steps ?? undefined} />
      <QueuedTray chatId={chatId} items={queued} onEdit={onEdit} />
      <ResolvedTray choices={resolved} />
    </div>
  )
}
