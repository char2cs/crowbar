import { useMemo } from 'react'
import { useShallow } from 'zustand/react/shallow'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import { useFollowingSend } from '@/features/agent/hooks/chat/use-following-send'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { openingPrompt } from '@/features/agent/stores/outbox/outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

function settledChoice(item: TranscriptItem | undefined): AgentChoice[] {
  return item?.kind === 'ask' && !item.choice.pending ? [item.choice] : []
}

function resolvedSinceLastMessage(feed: ChatFeed | undefined): AgentChoice[] {
  return (feed?.facts.decidedAsks ?? []).flatMap((id) => settledChoice(feed?.items.get(id)))
}

interface TopTrayState {
  steps: PlanItem[] | null
  queued: OutboxItem[]
  failed: OutboxItem | undefined
  resolved: AgentChoice[]
}

export function useTopTray(chatId: string, plan: PlanItem[] | undefined): TopTrayState {
  const outbox = useChatStore((s) => s.outbox[chatId])
  const opening = useChatStore((s) => openingPrompt(s.outbox[chatId], s.feeds[chatId])?.requestId)
  const following = useFollowingSend(chatId)
  const queued = useMemo(() => {
    const onItsWay = new Set([opening, ...following])
    return (outbox ?? []).filter((item) => item.state === 'queued' && !onItsWay.has(item.requestId))
  }, [outbox, opening, following])
  const failed = useMemo(() => (outbox ?? []).find((item) => item.state === 'failed'), [outbox])
  const typing = (outbox?.length ?? 0) > 0
  const resolved = useChatStore(
    useShallow((s) => (typing ? [] : resolvedSinceLastMessage(s.feeds[chatId]))),
  )
  const unfinished = plan?.some((step) => step.status !== 'done')
  return { steps: unfinished ? (plan ?? null) : null, queued, failed, resolved }
}
