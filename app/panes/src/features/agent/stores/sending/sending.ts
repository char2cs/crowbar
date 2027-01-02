import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { lastResult } from '@/features/agent/lib/last-result'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { SendFailure } from '@/features/agent/stores/sending/send-failure'

const BYTES_PER_KB = 1024
const MAX_PROMPT_TEXT_KB = 64
const MAX_PROMPT_TEXT_BYTES = MAX_PROMPT_TEXT_KB * BYTES_PER_KB
const SERVER_ERROR_STATUS = 500
const PENDING = 'pending'
const DELIVERED = 'delivered'
const FINISHED_STATES: readonly string[] = ['settled', 'refused', 'retracted']

const RECORDED_CODES: readonly ProblemCode[] = [
  'request_outcome_uncertain',
  'session_lost',
  'agent_not_started',
]

export const isRecorded = ({ code }: SendFailure) =>
  code !== undefined && RECORDED_CODES.includes(code)

export function isOutcomeUnknown(failure: SendFailure): boolean {
  const { status } = failure
  return !isRecorded(failure) && (status === undefined || status >= SERVER_ERROR_STATUS)
}

export function refusal(text: string): string | null {
  if (!text) return ''
  if (/!\[[^\]]*\]\(blob:/.test(text)) return 'Wait for the attached photo to finish uploading.'
  if (new TextEncoder().encode(text).byteLength > MAX_PROMPT_TEXT_BYTES) {
    return 'This prompt is too large to submit.'
  }
  return null
}

const NO_MOMENTS: readonly PromptMoment[] = []
const TURN: PromptMoment = 'turn'

export const takesMidTurn = (moments: readonly PromptMoment[]) => moments.includes(TURN)

export function momentsOf(providers: AgentProvider[], providerId: string | undefined) {
  return providers.find((p) => p.id === providerId)?.promptAcceptsDuring ?? NO_MOMENTS
}

function isBusy(feed: ChatFeed, moments: readonly PromptMoment[]): boolean {
  const { facts } = feed
  if (facts.compacting && !moments.includes('compaction')) return true
  const working = facts.running || feed.liveTail.length > 0
  const stopping = facts.stopping !== null && facts.stopping === facts.running?.turnId
  const refusesTurn = !takesMidTurn(moments) || stopping
  if (working && refusesTurn) return true
  const blocking = Object.values(facts.prompts).some((fact) => fact.state === PENDING)
  return blocking && moments.length === 0
}

export function joinsQueue(feed: ChatFeed | undefined, moments: readonly PromptMoment[]): boolean {
  if (!feed) return false
  const { queue, hold, openAsks } = feed.facts
  const isBehind = queue.length > 0 && !hold
  return isBehind || openAsks.length > 0 || isBusy(feed, moments)
}

export const isShown = (requestId: string, facts: TurnFacts) =>
  requestId in facts.prompts || facts.queue.some((message) => message.requestId === requestId)

const hasUserRow = (feed: ChatFeed) => feed.order.some((id) => feed.items.get(id)?.kind === 'user')

export function stillSending(items: SendingItem[], feed: ChatFeed | undefined): SendingItem[] {
  const left = items.filter((item) => {
    if (!feed) return !item.acked
    return item.carried ? !hasUserRow(feed) : !isShown(item.requestId, feed.facts)
  })
  return left.length === items.length ? items : left
}

export function isRetryable(feed: ChatFeed, items: SendingItem[], row: UserItem): boolean {
  const { requestId } = row
  const fact = requestId ? feed.facts.prompts[requestId] : undefined
  const isRetried = [...items, ...feed.facts.queue].some((item) => item.retryOf === requestId)
  if (!fact || isRetried) return false
  const ended = fact.state === DELIVERED && feed.facts.running?.turnId !== fact.turnId
  return ended || FINISHED_STATES.includes(fact.state)
}

const hasOpenSend = ({ sending, refused, unanswered }: ChatStoreState, chatId: string) =>
  chatId in sending || chatId in refused || Boolean(unanswered[chatId]?.length)

export function hasUnsettled(state: ChatStoreState, chatId: string): boolean {
  const queued = state.feeds[chatId]?.facts.queue.length ?? 0
  return queued > 0 || hasOpenSend(state, chatId)
}

export function pendingPromptMemo() {
  return lastResult(
    (prompts: TurnFacts['prompts']) => prompts,
    (prompts) => Object.values(prompts).some((fact) => fact.state === PENDING),
  )
}

export function deliveryPending(
  items: SendingItem[] | undefined,
  facts: TurnFacts | undefined,
  promptPending: ReturnType<typeof pendingPromptMemo>,
) {
  if (items?.length) return true
  return facts ? promptPending(facts.prompts) : false
}
