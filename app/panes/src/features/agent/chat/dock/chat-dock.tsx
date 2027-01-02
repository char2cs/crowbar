import type { ComponentProps, ReactNode, Ref } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { FailureActions } from '@/features/agent/transcript/lib/failure/failure-actions'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { BottomTray } from '@/features/agent/trays/bottom-tray'
import { TopTray } from '@/features/agent/trays/top-tray'
import { useModelHot } from '@/features/agent/trays/queue/use-model-hot'
import { AgentComposer } from '@/features/agent/composer/agent-composer'
import { ProviderBar } from '@/features/agent/controls/provider/provider-bar'
import { DockStack } from '@/features/agent/chat/dock/dock-stack'

interface ChatDockProps {
  wsId: string
  chatId: string
  blank: boolean
  dockRef: Ref<HTMLDivElement>
  plan: PlanItem[] | undefined
  providers: AgentProvider[]
  failureActions: FailureActions
  onStopShell?: (shellId: string) => void
  onEditQueued: (message: QueuedMessage) => void
  pickers: ReactNode
  note?: string
  waiting?: ReactNode
  error: string
  composer: Omit<ComponentProps<typeof AgentComposer>, 'wsId' | 'chatId' | 'placement'>
  footer?: ComponentProps<typeof ProviderBar>
}

function SessionNote({ note }: { note: string | undefined }) {
  if (!note) return null
  return (
    <p className="meta composer-note" data-testid="agent-session-note">
      {note}
    </p>
  )
}

function DockAlert({ error }: { error: string }) {
  if (!error) return null
  return (
    <p className="meta composer-note" role="alert">
      {error}
    </p>
  )
}

export function ChatDock({
  wsId,
  chatId,
  blank,
  dockRef,
  plan,
  providers,
  failureActions,
  onStopShell,
  onEditQueued,
  pickers,
  note,
  waiting,
  error,
  composer,
  footer,
}: ChatDockProps) {
  const modelHot = useModelHot(chatId)
  return (
    <DockStack
      blank={blank}
      dockRef={dockRef}
      topTray={
        !blank && (
          <TopTray
            wsId={wsId}
            chatId={chatId}
            plan={plan}
            providers={providers}
            actions={failureActions}
            onEdit={onEditQueued}
            offline={composer.offline}
          />
        )
      }
      pickers={!blank && pickers}
      notes={
        <>
          {waiting}
          <SessionNote note={note} />
        </>
      }
      pill={
        <AgentComposer
          wsId={wsId}
          chatId={chatId}
          placement={blank ? 'document' : 'dock'}
          {...composer}
        />
      }
      bottomTray={!blank && <BottomTray chatId={chatId} onStopShell={onStopShell} />}
      footer={!blank && footer && <ProviderBar {...footer} modelHot={modelHot} />}
      alert={<DockAlert error={error} />}
    />
  )
}
