import { useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/trays/turn-failure-tray.tsx
import { Button } from '@/components/ui/button/button'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { limitResetsAt, useChatTelemetry } from '@/features/agent/hooks/chat/use-chat-entity'
import { openModelPicker } from '@/features/agent/controls/model/model-picker-open'
=======
import { Button } from '@/components/ui/button/button'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { limitResetsAt, useChatTelemetry } from '@/features/agent/hooks/chat/use-chat-entity'
import { openModelPicker } from '@/features/agent/controls/model/model-picker-open'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/trays/failure/turn-failure-tray.tsx
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { MarkerItem } from '@/features/agent/stores/item/kind/marker-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/kind/user-item'
import { markerFailure } from '@/features/agent/transcript/lib/failure/marker-failure'
import type { FailureActions } from '@/features/agent/transcript/lib/failure/failure-actions'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'

const MARKERS_THAT_STOP = ['turn_failed', 'session_lost', 'runner_exited', 'turn_interrupted']

type Failure = NonNullable<ReturnType<typeof markerFailure>>

function endsSearch(feed: ChatFeed, item: TranscriptItem | undefined): boolean {
  if (item?.kind === 'user') {
    const refused = item.requestId && feed.facts.prompts[item.requestId]?.state === 'refused'
    return !refused
  }
  return item?.kind === 'marker' && MARKERS_THAT_STOP.includes(item.marker)
}

function newestDecisive(feed: ChatFeed): TranscriptItem | undefined {
  for (let i = feed.order.length - 1; i >= 0; i--) {
    const item = feed.items.get(feed.order[i])
    if (endsSearch(feed, item)) return item
  }
  return undefined
}

export function useNewestStop(chatId: string): MarkerItem | undefined {
  return useChatStore((s) => {
    const feed = s.feeds[chatId]
    if (!feed || (s.outbox[chatId]?.length ?? 0) > 0) return undefined
    const decisive = newestDecisive(feed)
    return decisive?.kind === 'marker' && markerFailure(decisive) ? decisive : undefined
  })
}

function isPromptOf(item: TranscriptItem | undefined, turnId: string): item is UserItem {
  return item?.kind === 'user' && item.turnId === turnId
}

function findPrompt(feed: ChatFeed, turnId: string): UserItem | undefined {
  for (const id of feed.order) {
    const item = feed.items.get(id)
    if (isPromptOf(item, turnId)) return item
  }
  return undefined
}

function usePromptOf(chatId: string, turnId: string | undefined): string | undefined {
  return useChatStore((s) => {
    const feed = s.feeds[chatId]
    if (!feed || !turnId) return undefined
    return findPrompt(feed, turnId)?.requestId
  })
}

function RetryButton({ requestId, retry }: { requestId: string; retry: FailureActions['retry'] }) {
  const [sent, setSent] = useState(false)
  const send = () => {
    setSent(true)
    retry(requestId)
  }
  return (
    <Button size="sm" disabled={sent} onClick={send}>
      Retry
    </Button>
  )
}

const hasCatalogue = (providers: AgentProvider[]) =>
  providers.some((p) => p.connected && p.enabled && p.modelSelect && (p.models?.length ?? 0) > 0)

function FailureButtons({
  way,
  chatId,
  providers,
  actions,
  requestId,
}: {
  way: Failure['way']
  chatId: string
  providers: AgentProvider[]
  actions: FailureActions
  requestId: string | undefined
}) {
  if (way === 'switch-model' && hasCatalogue(providers)) {
    return (
      <Button
        size="sm"
        variant="outline"
        className="bg-background"
        onClick={() => openModelPicker(chatId)}
      >
        Switch model
      </Button>
    )
  }
  if (way === 'sign-in') {
    return (
      <Button size="sm" onClick={actions.openTerminal}>
        Sign in
      </Button>
    )
  }
  if (way === 'new-conversation') {
    return (
      <Button size="sm" onClick={actions.newConversation}>
        New conversation
      </Button>
    )
  }
  if (way === 'retry' && requestId !== undefined) {
    return <RetryButton requestId={requestId} retry={actions.retry} />
  }
  return null
}

export function TurnFailureTray({
  chatId,
  item,
  providers,
  actions,
}: {
  chatId: string
  item: MarkerItem
  providers: AgentProvider[]
  actions: FailureActions
}) {
  const telemetry = useChatTelemetry(chatId)
  const provider = useChatStore((s) =>
    item.turnId ? s.feeds[chatId]?.facts.providers[item.turnId] : undefined,
  )
  const requestId = usePromptOf(chatId, item.turnId)
  const name = providers.find((p) => p.id === provider)?.displayName
  const failure = markerFailure(item, { provider: name, resetsAt: limitResetsAt(telemetry) })
  if (!failure) return null
  const buttons = (
    <FailureButtons
      way={failure.way}
      chatId={chatId}
      providers={providers}
      actions={actions}
      requestId={requestId}
    />
  )
  return (
    <FailureNotice
      tone={failure.tone}
      headline={failure.headline}
      hint={failure.hint}
      headlineTestId="agent-failed-reason"
      actions={buttons}
    />
  )
}
