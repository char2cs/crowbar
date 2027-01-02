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
  isShown,
  refusal,
  stillSending,
} from '@/features/agent/stores/sending/sending'
import { mintRequestId } from '@/features/agent/stores/sending/mint-request-id'
import {
  dropUnanswered,
  holdUnanswered,
  putBack,
  recallUnanswered,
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

function followFeeds(state: ChatStoreState, prev: ChatStoreState) {
  if (state.feeds === prev.feeds) return
  for (const chatId of Object.keys(state.sending)) update(chatId, (items) => items)
}

chatStore.subscribe(followFeeds)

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
  if (item.again) return dropSending(chatId, item.requestId)
  update(chatId, (items) =>
    items.map((sent) =>
      sent.requestId === item.requestId ? { ...sent, acked: true as const } : sent,
    ),
  )
}

function onRefused(chatId: string, item: SendingItem, failure: SendFailure) {
  const { requestId, text } = item
  const facts = chatStore.getState().feeds[chatId]?.facts
  const isOpen = isOutcomeUnknown(failure)
  const hasArrived = facts !== undefined && isShown(requestId, facts)
  if (isOpen && !hasArrived) holdUnanswered(chatId, item)
  dropSending(chatId, requestId)
  if (isOpen) return
  const wasThere = item.again && failure.code === ID_IN_USE
  if (wasThere) return
  const { refused } = chatStore.getState()
  chatStore.setState({ refused: { ...refused, [chatId]: { failure } } })
  if (!isRecorded(failure) && !item.retryOf) putBack(chatId, text)
}

const isSaidInTheTray = (failure: SendFailure) =>
  isOutcomeUnknown(failure) ||
  (failure.code !== undefined && SHOWN_WITHOUT_A_TOAST.includes(failure.code))

async function post(chatId: string, item: SendingItem): Answer {
  const { wsId, text, requestId, provider = '', model, effort, retryOf } = item
  const choice = { provider, model, effort, retryOf }
  try {
    await submitAgentPrompt({ wsId, id: chatId, text, clientRequestId: requestId, ...choice })
    rememberPick(chatId, item)
    onAccepted(chatId, item)
    return undefined
  } catch (error) {
    const failure = failureOf(error)
    onRefused(chatId, item, failure)
    if (!isSaidInTheTray(failure)) report(error, { action: 'Couldn’t send the prompt' })
    return failure
  }
}

function start(chatId: string, item: SendingItem) {
  dismissRefusal(chatId)
  update(chatId, (items) => [...items, item])
  answers.keep(item.requestId, post(chatId, item))
}

export function sendAgain(chatId: string, requestId: string): boolean {
  const send = unansweredOf(chatId).find((held) => held.requestId === requestId)
  if (!send || send.takingBack) return false
  start(chatId, { ...send, again: true })
  dropUnanswered(chatId, requestId)
  return true
}

function sentAgain(chatId: string, isSame: (send: SendingItem) => boolean): boolean {
  const send = unansweredOf(chatId).find((held) => !held.takingBack && isSame(held))
  return send !== undefined && sendAgain(chatId, send.requestId)
}

export function sendPrompt(wsId: string, chatId: string, input: PromptInput): SendResult {
  const text = input.text.trim()
  const refused = refusal(text)
  if (refused !== null) return refused ? { ok: false, error: refused } : { ok: false }
  recallUnanswered(chatId)
  if (sentAgain(chatId, (send) => send.text === text)) return { ok: true }
  const enteredAt = new Date().toISOString()
  start(chatId, { ...input, text, wsId, requestId: mintRequestId(), enteredAt })
  return { ok: true }
}

export function retryPrompt(wsId: string, chatId: string, requestId: string) {
  if (sentAgain(chatId, (send) => send.retryOf === requestId)) return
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
