import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import { PlanTray } from '@/features/agent/trays/queue/plan-tray'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { QueueHoldNotice } from '@/features/agent/trays/queue/queue-hold-notice'
import { QueuedTray } from '@/features/agent/trays/queue/queued-tray'
import { SendFailureTray } from '@/features/agent/trays/failure/send-failure-tray'
import { UnansweredTray } from '@/features/agent/trays/failure/unanswered-tray'
import { ResolvedTray } from '@/features/agent/trays/queue/resolved-tray'
import { OfflineNotice } from '@/features/agent/trays/failure/offline-notice'
import { TurnFailureTray, useNewestStop } from '@/features/agent/trays/failure/turn-failure-tray'
import { useTopTray } from '@/features/agent/trays/use-top-tray'
import type { FailureActions } from '@/features/agent/transcript/lib/failure/failure-actions'

interface TopTrayProps {
  wsId: string
  chatId: string
  plan: PlanItem[] | undefined
  providers: AgentProvider[]
  actions: FailureActions
  onEdit: (message: QueuedMessage) => void
  offline?: boolean
}

export function TopTray(props: TopTrayProps) {
  const { wsId, chatId, plan, providers, actions, onEdit, offline } = props
  const { steps, queued, arriving, hold, isRefused, unanswered, resolved } = useTopTray(
    chatId,
    plan,
  )
  const stop = useNewestStop(chatId)
  const waiting = queued.length + arriving.length + unanswered.length
  const isUnsent = isRefused || waiting > 0
  const idle = !offline && !isUnsent && !stop && !steps && resolved.length === 0
  if (idle) return null
  return (
    <div className="tray-top" data-testid="agent-top-tray">
      <div className="tray-rows">
        {offline && <OfflineNotice />}
        {stop && (
          <TurnFailureTray chatId={chatId} item={stop} providers={providers} actions={actions} />
        )}
        <SendFailureTray chatId={chatId} />
        <UnansweredTray
          wsId={wsId}
          chatId={chatId}
          sends={unanswered}
          onEdit={onEdit}
          offline={offline}
        />
        <PlanTray plan={steps ?? undefined} />
        {hold && <QueueHoldNotice wsId={wsId} chatId={chatId} hold={hold} offline={offline} />}
        <QueuedTray
          wsId={wsId}
          chatId={chatId}
          queued={queued}
          arriving={arriving}
          onEdit={onEdit}
          offline={offline}
        />
        <ResolvedTray choices={resolved} />
      </div>
    </div>
  )
}
