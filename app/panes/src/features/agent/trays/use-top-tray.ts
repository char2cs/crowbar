import { useShallow } from 'zustand/react/shallow'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import { useInFlight } from '@/features/agent/hooks/chat/use-in-flight'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { QueueHold } from '@/features/agent/stores/prompt/queue/queue-hold'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { hasUnsettled } from '@/features/agent/stores/sending/sending'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

const NO_QUEUE: QueuedMessage[] = []

function settledChoice(item: TranscriptItem | undefined): AgentChoice[] {
  return item?.kind === 'ask' && !item.choice.pending ? [item.choice] : []
}

function resolvedSinceLastMessage(feed: ChatFeed | undefined): AgentChoice[] {
  return (feed?.facts.decidedAsks ?? []).flatMap((id) => settledChoice(feed?.items.get(id)))
}

const NO_SENDS: UnansweredSend[] = []
const AT_TERMINAL: QueueHold = { reason: 'at_terminal' }

function useUnanswered(chatId: string, queued: QueuedMessage[]): UnansweredSend[] {
  const sends = useChatStore((s) => s.unanswered[chatId] ?? NO_SENDS)
  return sends.filter((send) => !queued.some((message) => message.requestId === send.requestId))
}

function useHold(chatId: string, queued: QueuedMessage[]): QueueHold | null {
  const hold = useChatStore((s) => s.feeds[chatId]?.facts.hold ?? null)
  const isAtTerminal = useChatField(chatId, (chat) => chat?.surface === 'terminal')
  const waitsForChat = isAtTerminal && queued.length > 0
  return hold ?? (waitsForChat ? AT_TERMINAL : null)
}

interface TopTrayState {
  steps: PlanItem[] | null
  queued: QueuedMessage[]
  arriving: QueuedMessage[]
  hold: QueueHold | null
  isRefused: boolean
  unanswered: UnansweredSend[]
  resolved: AgentChoice[]
}

export function useTopTray(chatId: string, plan: PlanItem[] | undefined): TopTrayState {
  const queued = useChatStore((s) => s.feeds[chatId]?.facts.queue ?? NO_QUEUE)
  const hold = useHold(chatId, queued)
  const unanswered = useUnanswered(chatId, queued)
  const isRefused = useChatStore((s) => chatId in s.refused)
  const { queueing: arriving } = useInFlight(chatId)
  const isTyping = useChatStore((s) => hasUnsettled(s, chatId))
  const resolved = useChatStore(
    useShallow((s) => (isTyping ? [] : resolvedSinceLastMessage(s.feeds[chatId]))),
  )
  const unfinished = plan?.some((step) => step.status !== 'done')
  const steps = unfinished ? (plan ?? null) : null
  return { steps, queued, arriving, hold, isRefused, unanswered, resolved }
}
