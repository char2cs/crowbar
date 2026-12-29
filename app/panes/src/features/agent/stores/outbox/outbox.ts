import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { lastResult } from '@/features/agent/lib/last-result'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { SendFailure } from '@/features/agent/stores/outbox/send-failure'
import type { Retractable } from '@/features/agent/stores/outbox/retractable'

const BYTES_PER_KB = 1024
const MAX_PROMPT_TEXT_KB = 64
const MAX_PROMPT_TEXT_BYTES = MAX_PROMPT_TEXT_KB * BYTES_PER_KB
const SERVER_ERROR_STATUS = 500
const QUEUED = 'queued'
const SENDING = 'sending'
const FAILED = 'failed'
const PENDING = 'pending'
const DELIVERED = 'delivered'
const FINISHED_STATES: readonly string[] = ['settled', 'refused', 'retracted']

export const SESSION_LOST_TEXT = 'The session was lost. Start a new conversation to send this.'

const RECORDED_CODES: readonly ProblemCode[] = ['request_outcome_uncertain', 'session_lost']

const recorded = (code?: ProblemCode) => code !== undefined && RECORDED_CODES.includes(code)
const unknownOutcome = (failure: SendFailure) =>
  failure.status === undefined || failure.status >= SERVER_ERROR_STATUS

export const mayBeHeld = (failure: SendFailure) => unknownOutcome(failure) || recorded(failure.code)

export function refusal(text: string): string | null {
  if (!text) return ''
  if (/!\[[^\]]*\]\(blob:/.test(text)) return 'Wait for the attached photo to finish uploading.'
  if (new TextEncoder().encode(text).byteLength > MAX_PROMPT_TEXT_BYTES) {
    return 'This prompt is too large to submit.'
  }
  return null
}

const refusedOutright = (item: OutboxItem) =>
  item.state === FAILED && !item.sameIdRetry && !recorded(item.code)

const NO_MOMENTS: readonly PromptMoment[] = []
const TURN: PromptMoment = 'turn'

export const takesMidTurn = (moments: readonly PromptMoment[]) => moments.includes(TURN)

export function momentsOf(providers: AgentProvider[], providerId: string | undefined) {
  return providers.find((p) => p.id === providerId)?.promptAcceptsDuring ?? NO_MOMENTS
}

function heldByFeed(feed: ChatFeed, moments: readonly PromptMoment[]): boolean {
  const { facts } = feed
  if (facts.compacting && !moments.includes('compaction')) return true
  const busy = facts.running || feed.liveTail.length > 0
  const stopping = facts.stopping !== null && facts.stopping === facts.running?.turnId
  const refusesTurn = !takesMidTurn(moments) || stopping
  if (busy && refusesTurn) return true
  const blocking = Object.values(facts.prompts).some((fact) => fact.state === PENDING)
  return blocking && moments.length === 0
}

const handedOver = (item: OutboxItem) => item.state === SENDING && item.acked === true

const mustWait = (item: OutboxItem) => item.state !== QUEUED || item.retractOnAck === true

export function nextToSend(items: OutboxItem[], feed: ChatFeed, moments: readonly PromptMoment[]) {
  const midTurn = takesMidTurn(moments)
  const head = items.find((item) => !refusedOutright(item) && !(midTurn && handedOver(item)))
  if (!head || mustWait(head)) return undefined
  return heldByFeed(feed, moments) ? undefined : head
}

export function followingASend(
  items: OutboxItem[],
  feed: ChatFeed,
  moments: readonly PromptMoment[],
): string[] {
  const live = items.filter((item) => !refusedOutright(item))
  const posting = live.some((item) => item.state === SENDING && !item.acked)
  const onTheWay = posting && takesMidTurn(moments)
  if (!onTheWay || heldByFeed(feed, moments)) return []
  const behind = live.slice(live.map((item) => item.state).lastIndexOf(SENDING) + 1)
  const stop = behind.findIndex(mustWait)
  return behind.slice(0, stop < 0 ? behind.length : stop).map((item) => item.requestId)
}

export function openingPrompt(items: OutboxItem[] | undefined, feed: ChatFeed | undefined) {
  const unopened = !feed || (feed.status === 'connecting' && feed.order.length === 0)
  const head = items?.[0]
  return unopened && head?.state === QUEUED ? head : undefined
}

function mark(items: OutboxItem[], requestId: string, change: Partial<OutboxItem>) {
  const at = items.findIndex((item) => item.requestId === requestId)
  const current = items[at]
  if (!current) return items
  const next = [...items]
  next[at] = { ...current, ...change }
  return next
}

export const onSending = (items: OutboxItem[], requestId: string) =>
  mark(items, requestId, { state: SENDING, error: undefined, code: undefined })

export const onSent = (items: OutboxItem[], requestId: string) =>
  mark(items, requestId, { acked: true })

export function onSendFailed(items: OutboxItem[], requestId: string, failure: SendFailure) {
  if (failure.code === 'chat_busy') return mark(items, requestId, { state: QUEUED })
  return mark(items, requestId, {
    state: FAILED,
    acked: false,
    code: failure.code,
    sameIdRetry: unknownOutcome(failure),
    error: failure.code === 'session_lost' ? SESSION_LOST_TEXT : failure.message,
  })
}

export function retryFailed(items: OutboxItem[], requestId: string, freshId: string) {
  const item = items.find((candidate) => candidate.requestId === requestId)
  if (item?.state !== FAILED) return items
  return mark(items, requestId, {
    requestId: item.sameIdRetry ? requestId : freshId,
    state: QUEUED,
    error: undefined,
    code: undefined,
    sameIdRetry: undefined,
  })
}

export function retryRow(
  items: OutboxItem[],
  facts: TurnFacts,
  row: UserItem,
  fresh: OutboxItem,
): OutboxItem[] {
  const fact = row.requestId ? facts.prompts[row.requestId] : undefined
  const ended = fact?.state === DELIVERED && facts.running?.turnId !== fact.turnId
  const finished = ended || (fact !== undefined && FINISHED_STATES.includes(fact.state))
  if (!finished) return items
  if (items.some((item) => item.retryOf === row.requestId)) return items
  return [...items, { ...fresh, retryOf: row.requestId }]
}

export function onRowsApplied(items: OutboxItem[], facts: TurnFacts): OutboxItem[] {
  const left = items.filter((item) => !(item.requestId in facts.prompts))
  return left.length === items.length ? items : left
}

const hasUserRow = (feed: ChatFeed) => feed.order.some((id) => feed.items.get(id)?.kind === 'user')

export function onCarriedShown(items: OutboxItem[], feed: ChatFeed): OutboxItem[] {
  if (!items.some((item) => item.carried) || !hasUserRow(feed)) return items
  return items.filter((item) => !item.carried)
}

const spoke = (feed: ChatFeed, turnId: string) =>
  feed.facts.output[turnId] === true ||
  feed.liveTail.some((id) => feed.items.get(id)?.turnId === turnId)

export function promptSpoke(feed: ChatFeed | undefined, requestId: string) {
  const fact = feed?.facts.prompts[requestId]
  const turnId =
    fact?.state === 'delivered' || fact?.state === 'retracted' ? fact.turnId : undefined
  return feed !== undefined && turnId !== undefined && spoke(feed, turnId)
}

const heldPrompt = (requestId: string, text: string): Retractable => ({
  kind: 'held',
  requestId,
  text,
})

const stopIfRunning = (feed: ChatFeed): Retractable | null =>
  feed.facts.running ? { kind: 'stop' } : null

function retractableItem(newest: OutboxItem): Retractable {
  if (newest.state === SENDING && !newest.acked) return { kind: 'in_flight', item: newest }
  if (newest.state === SENDING) return heldPrompt(newest.requestId, newest.text)
  const failedHeld = newest.state === FAILED && (newest.sameIdRetry || recorded(newest.code))
  if (failedHeld) return heldPrompt(newest.requestId, newest.text)
  return { kind: 'unsent', item: newest }
}

const isCrowbarPrompt = (item: TranscriptItem | undefined): item is UserItem =>
  item?.kind === 'user' && item.origin === 'crowbar'

function lastCrowbarPrompt(feed: ChatFeed): UserItem | undefined {
  return feed.order.reduceRight<UserItem | undefined>((found, id) => {
    const candidate = feed.items.get(id)
    return found ?? (isCrowbarPrompt(candidate) ? candidate : undefined)
  }, undefined)
}

function retractablePrompt(feed: ChatFeed, item: UserItem | undefined): Retractable | null {
  const requestId = item?.requestId
  if (!item || !requestId) return stopIfRunning(feed)
  const fact = feed.facts.prompts[requestId]
  if (fact?.state === PENDING) return heldPrompt(requestId, item.text)
  if (fact?.state !== DELIVERED) return stopIfRunning(feed)
  if (fact.turnId !== feed.facts.running?.turnId) return stopIfRunning(feed)
  return spoke(feed, fact.turnId) ? { kind: 'stop' } : heldPrompt(requestId, item.text)
}

export function newestRetractable(items: OutboxItem[], feed: ChatFeed): Retractable | null {
  const newest = items.at(-1)
  if (newest?.carried) return stopIfRunning(feed)
  if (newest) return retractableItem(newest)
  return retractablePrompt(feed, lastCrowbarPrompt(feed))
}

export function pendingPromptMemo() {
  return lastResult(
    (prompts: TurnFacts['prompts']) => prompts,
    (prompts) => Object.values(prompts).some((fact) => fact.state === PENDING),
  )
}

export function deliveryPending(
  items: OutboxItem[] | undefined,
  facts: TurnFacts | undefined,
  promptPending: ReturnType<typeof pendingPromptMemo>,
) {
  if (items?.some((item) => item.state === SENDING)) return true
  return facts ? promptPending(facts.prompts) : false
}
