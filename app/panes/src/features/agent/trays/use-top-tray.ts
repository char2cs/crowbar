import { useShallow } from 'zustand/react/shallow'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import { useInFlight } from '@/features/agent/hooks/chat/use-in-flight'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { QueueHold } from '@/features/agent/stores/prompt/queue/queue-hold'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

const NO_QUEUE: QueuedMessage[] = []

function settledChoice(item: TranscriptItem | undefined): AgentChoice[] {
  return item?.kind === 'ask' && !item.choice.pending ? [item.choice] : []
}

function resolvedSinceLastMessage(feed: ChatFeed | undefined): AgentChoice[] {
  return (feed?.facts.decidedAsks ?? []).flatMap((id) => settledChoice(feed?.items.get(id)))
}

interface TopTrayState {
  steps: PlanItem[] | null
  queued: QueuedMessage[]
  arriving: QueuedMessage[]
  hold: QueueHold | null
  isRefused: boolean
  resolved: AgentChoice[]
}

export function useTopTray(chatId: string, plan: PlanItem[] | undefined): TopTrayState {
  const queued = useChatStore((s) => s.feeds[chatId]?.facts.queue ?? NO_QUEUE)
  const hold = useChatStore((s) => s.feeds[chatId]?.facts.hold ?? null)
  const isRefused = useChatStore((s) => chatId in s.refused)
  const isSending = useChatStore((s) => chatId in s.sending)
  const { queueing: arriving } = useInFlight(chatId)
  const isTyping = isSending || isRefused || queued.length > 0
  const resolved = useChatStore(
    useShallow((s) => (isTyping ? [] : resolvedSinceLastMessage(s.feeds[chatId]))),
  )
  const unfinished = plan?.some((step) => step.status !== 'done')
  const steps = unfinished ? (plan ?? null) : null
  return { steps, queued, arriving, hold, isRefused, resolved }
}
