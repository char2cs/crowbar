import { ApiError } from '@/lib/errors/problem/api-error'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { report } from '@/lib/errors/report'
import { actionErrorMessage } from '@/features/hosts/lib/host-failure-notice'
import { submitAgentPrompt } from '@/features/agent/api/chat/agent-chat-commands'
import { chatHostOf } from '@/lib/host/host-resolve'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import { patchEntities } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import {
  isOutcomeUnknown,
  isRecorded,
  isRetryable,
  refusal,
  stillSending,
} from '@/features/agent/stores/sending/sending'
import { mintRequestId } from '@/features/agent/stores/sending/mint-request-id'
import { flights } from '@/features/agent/stores/sending/unanswered/flights'
import { canLeave, hasNotLeft, onWayOut } from '@/features/agent/stores/sending/unanswered/leaving'
import { savedSend, saveSend } from '@/features/agent/stores/sending/unanswered/saved-sends'
import { leaveOpen, recallSends } from '@/features/agent/stores/sending/unanswered/settling'
import {
  closeSend,
  hideUnanswered,
  putBack,
  unansweredOf,
} from '@/features/agent/stores/sending/unanswered/unanswered'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'
import type { SendFailure } from '@/features/agent/stores/sending/send-failure'
import type { SendResult } from '@/features/agent/stores/sending/send-result'

const NO_ITEMS: SendingItem[] = []
const ID_IN_USE: ProblemCode = 'request_id_conflict'
const SHOWN_WITHOUT_A_TOAST: readonly ProblemCode[] = [
  'chat_busy',
  'session_lost',
  'agent_not_started',
  'failed_dependency',
]

type Answer = Promise<SendFailure | undefined>

function createAnswers() {
  const answers = new Map<string, Answer>()
  const of = (requestId: string) => answers.get(requestId)
  function keep(requestId: string, answer: Answer): void {
    answers.set(requestId, answer)
    void answer.finally(() => answers.delete(requestId))
  }
  return { of, keep }
}

const answers = createAnswers()

export const answerTo = answers.of

export function sendingOf(chatId: string): SendingItem[] {
  return chatStore.getState().sending[chatId] ?? NO_ITEMS
}

function update(chatId: string, change: (items: SendingItem[]) => SendingItem[]) {
  const before = sendingOf(chatId)
  const next = stillSending(change(before), chatStore.getState().feeds[chatId])
  if (next === before) return
  const { [chatId]: _old, ...rest } = chatStore.getState().sending
  chatStore.setState({ sending: next.length > 0 ? { ...rest, [chatId]: next } : rest })
}

export const dropSending = (chatId: string, requestId: string) =>
  update(chatId, (items) => items.filter((item) => item.requestId !== requestId))

export function dismissRefusal(chatId: string) {
  const { [chatId]: dismissed, ...rest } = chatStore.getState().refused
  if (dismissed) chatStore.setState({ refused: rest })
}

function put(chatId: string, item: SendingItem) {
  update(chatId, (items) => {
    const isThere = items.some((sent) => sent.requestId === item.requestId)
    if (!isThere) return [...items, item]
    return items.map((sent) => (sent.requestId === item.requestId ? item : sent))
  })
}

export function failureOf(error: unknown): SendFailure {
  const message = actionErrorMessage(error, String(error))
  if (error instanceof ApiError) return { status: error.status, code: error.problem.code, message }
  return { message }
}

function rememberPick(chatId: string, item: SendingItem) {
  const hostId = chatHostOf(chatId)
  const picked = item.model !== undefined || item.effort !== undefined
  if (!hostId || !picked) return
  const pick = { model: item.model ?? '', effort: item.effort ?? '' }
  patchEntities('chat', { [entityKey(hostId, chatId)]: pick })
}

function onAccepted(chatId: string, item: SendingItem) {
  closeSend(chatId, item.requestId)
  if (item.again) return dropSending(chatId, item.requestId)
  const mine = sendingOf(chatId).find((sent) => sent.requestId === item.requestId)
  if (mine) put(chatId, { ...mine, acked: true })
}

function onRefused(chatId: string, item: SendingItem, failure: SendFailure) {
  const { requestId, again } = item
  dropSending(chatId, requestId)
  if (isOutcomeUnknown(failure)) return leaveOpen(chatId, requestId)
  const wasThere = again && failure.code === ID_IN_USE
  if (wasThere) return void closeSend(chatId, requestId)
  const { refused } = chatStore.getState()
  chatStore.setState({ refused: { ...refused, [chatId]: { failure } } })
  const isStillOpen = again && !isRecorded(failure)
  if (isStillOpen) return leaveOpen(chatId, requestId)
  const held = closeSend(chatId, requestId)
  const isOwed = !isRecorded(failure) && !item.retryOf
  if (held && isOwed) putBack(chatId, held.text)
}

const isSaidInTheTray = (failure: SendFailure) =>
  isOutcomeUnknown(failure) ||
  (failure.code !== undefined && SHOWN_WITHOUT_A_TOAST.includes(failure.code))

function submit(chatId: string, item: SendingItem) {
  const { wsId, text, requestId, provider = '', model, effort, retryOf } = item
  const choice = { provider, model, effort, retryOf }
  const prompt = { wsId, id: chatId, text, clientRequestId: requestId, ...choice }
  return flights.during(requestId, () => submitAgentPrompt(prompt))
}

function onFailed(chatId: string, item: SendingItem, error: unknown): SendFailure {
  const failure = failureOf(error)
  if (hasNotLeft(error)) {
    stay(chatId, item)
    return failure
  }
  onRefused(chatId, item, failure)
  if (!isSaidInTheTray(failure)) report(error, { action: 'Couldn’t send the prompt' })
  return failure
}

async function post(chatId: string, item: SendingItem): Answer {
  try {
    await submit(chatId, item)
    rememberPick(chatId, item)
    onAccepted(chatId, item)
    return undefined
  } catch (error) {
    return onFailed(chatId, item, error)
  }
}

const waitingIn = (chatId: string) => sendingOf(chatId).filter((item) => item.unsent)

function go(chatId: string, item: SendingItem): Answer {
  const sent = saveSend(chatId, { ...item, unsent: undefined, busy: true })
  put(chatId, sent)
  const answer = post(chatId, sent)
  answers.keep(item.requestId, answer)
  return answer
}

async function sendWaiting(chatId: string): Promise<void> {
  const [next] = waitingIn(chatId)
  if (!next || !canLeave(chatId)) return
  const isStillOurs = savedSend(chatId, next.requestId) !== null
  await (isStillOurs ? go(chatId, next) : dropSending(chatId, next.requestId))
  if (!waitingIn(chatId).some((item) => item.requestId === next.requestId)) {
    return sendWaiting(chatId)
  }
}

function createWayOut() {
  const leaving = new Set<string>()
  let stop: (() => void) | undefined
  async function letOut(chatId: string): Promise<void> {
    if (leaving.has(chatId) || !canLeave(chatId)) return
    leaving.add(chatId)
    await sendWaiting(chatId).finally(() => leaving.delete(chatId))
  }
  function check(): void {
    const chats = Object.keys(chatStore.getState().sending)
    const waiting = chats.filter((chatId) => waitingIn(chatId).length > 0)
    for (const chatId of waiting) void letOut(chatId)
    if (waiting.length > 0) return
    stop?.()
    stop = undefined
  }
  function watch(): void {
    stop ??= onWayOut(check)
  }
  return { letOut, watch }
}

const wayOut = createWayOut()

function hold(chatId: string, item: SendingItem) {
  put(chatId, saveSend(chatId, { ...item, unsent: true }))
  wayOut.watch()
}

function stay(chatId: string, item: SendingItem) {
  if (!item.again) return hold(chatId, item)
  dropSending(chatId, item.requestId)
  leaveOpen(chatId, item.requestId)
}

function start(chatId: string, item: SendingItem) {
  dismissRefusal(chatId)
  const isNext = waitingIn(chatId).length === 0
  if (isNext && canLeave(chatId)) return void go(chatId, item)
  hold(chatId, item)
}

function recall(chatId: string) {
  const unsent = recallSends(chatId)
  if (unsent.length === 0) return
  for (const send of unsent) put(chatId, send)
  wayOut.watch()
  void wayOut.letOut(chatId)
}

function followFeeds(state: ChatStoreState, prev: ChatStoreState) {
  if (state.feeds === prev.feeds) return
  for (const chatId of Object.keys(state.sending)) update(chatId, (items) => items)
  for (const chatId of Object.keys(state.feeds)) if (!prev.feeds[chatId]) recall(chatId)
}

chatStore.subscribe(followFeeds)

export function takeUnsent(chatId: string, requestId: string): string | null {
  dropSending(chatId, requestId)
  return closeSend(chatId, requestId)?.text ?? null
}

export function sendAgain(chatId: string, requestId: string): boolean {
  const send = unansweredOf(chatId).find((held) => held.requestId === requestId)
  if (!send || send.takeBack) return false
  hideUnanswered(chatId, requestId)
  dismissRefusal(chatId)
  void go(chatId, { ...send, again: true })
  return true
}

export function sendPrompt(wsId: string, chatId: string, input: PromptInput): SendResult {
  const text = input.text.trim()
  const refused = refusal(text)
  if (refused !== null) return refused ? { ok: false, error: refused } : { ok: false }
  const enteredAt = new Date().toISOString()
  start(chatId, { ...input, text, wsId, requestId: mintRequestId(), enteredAt })
  return { ok: true }
}

export function retryPrompt(wsId: string, chatId: string, requestId: string) {
  if (unansweredOf(chatId).some((send) => send.retryOf === requestId)) return
  const feed = chatStore.getState().feeds[chatId]
  const row = feed?.items.get(`p:${requestId}`)
  if (!feed || row?.kind !== 'user') return
  if (!isRetryable(feed, sendingOf(chatId), row)) return
  start(chatId, { requestId: mintRequestId(), wsId, text: row.text, retryOf: requestId })
}

export function recordCarriedPrompt(chatId: string, text: string): void {
  const item: SendingItem = { requestId: mintRequestId(), wsId: chatId, text, carried: true }
  update(chatId, (items) => [...items, item])
}

export function dropCarriedPrompt(chatId: string): void {
  update(chatId, (items) => items.filter((item) => !item.carried))
}

function forgetSending(chatId: string) {
  update(chatId, () => NO_ITEMS)
  dismissRefusal(chatId)
}
forgetWithChat(forgetSending)
