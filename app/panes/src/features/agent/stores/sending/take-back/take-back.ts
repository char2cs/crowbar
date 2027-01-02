import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { chatHostOf } from '@/lib/host/host-resolve'
import { ApiError, isNotFoundError } from '@/lib/errors/problem/api-error'
import { report } from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'
import {
  retractPrompt,
  sendQueued,
  stopChat,
  switchToNative,
} from '@/features/agent/api/chat/agent-chat-commands'
import type { RetractReach } from '@/features/agent/api/chat/retract-reach'
import { chatStore } from '@/features/agent/stores/chat-store'
import { clearStopping, markStopping } from '@/features/agent/stores/feed/feed-folds'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import {
  answerTo,
  dropSending,
  failureOf,
  sendingOf,
} from '@/features/agent/stores/sending/prompt-sender'
import { isOutcomeUnknown, isRecorded } from '@/features/agent/stores/sending/sending'
import {
  newestRetractable,
  promptSpoke,
} from '@/features/agent/stores/sending/take-back/newest-retractable'
import {
  dropUnanswered,
  holdUnanswered,
  unansweredOf,
} from '@/features/agent/stores/sending/unanswered/unanswered'

const CONFLICT_STATUS = 409
const WITH_PROVIDER = 'Its provider already has this prompt'

const isSame = (requestId: string) => (send: QueuedMessage) => send.requestId === requestId

function ownSend(chatId: string, requestId: string): SendingItem | undefined {
  return [...sendingOf(chatId), ...unansweredOf(chatId)].find(isSame(requestId))
}

function letGo(chatId: string, requestId: string): void {
  dropSending(chatId, requestId)
  dropUnanswered(chatId, requestId)
}

async function takeBack(
  wsId: string,
  chatId: string,
  { requestId, text }: QueuedMessage,
  reach: RetractReach,
): Promise<string | null> {
  const own = ownSend(chatId, requestId)
  try {
    const answer = await retractPrompt(wsId, chatId, requestId, reach)
    letGo(chatId, requestId)
    const spoke = promptSpoke(chatStore.getState().feeds[chatId], requestId)
    return answer.state === 'interrupted' && spoke ? null : answer.text
  } catch (error) {
    const isLost = isOutcomeUnknown(failureOf(error))
    if (isLost) holdUnanswered(chatId, { requestId, text, wsId, ...own, takingBack: true })
    if (!isNotFoundError(error)) return takeBackFailed(error)
    letGo(chatId, requestId)
    return own ? text : null
  }
}

function takeBackFailed(error: unknown): null {
  if (error instanceof ApiError && error.problem.code === 'prompt_with_provider') {
    toastManager.add({ type: 'error', title: WITH_PROVIDER, description: 'Stop ends its turn.' })
    return null
  }
  const conflict = error instanceof ApiError && error.status === CONFLICT_STATUS
  if (!conflict) report(error, { action: 'Couldn’t take the prompt back' })
  return null
}

async function takeBackOnceAnswered(
  wsId: string,
  chatId: string,
  message: QueuedMessage,
): Promise<string | null> {
  const failure = await answerTo(message.requestId)
  const wasRefused = failure && !isRecorded(failure) && !isOutcomeUnknown(failure)
  if (wasRefused) return null
  return takeBack(wsId, chatId, message, 'anywhere')
}

function createTakeBacks() {
  const running = new Map<string, Promise<string | null>>()
  function settle(requestId: string, toast: string) {
    running.delete(requestId)
    toastManager.close(toast)
  }
  function once(requestId: string, take: () => Promise<string | null>) {
    const already = running.get(requestId)
    if (already) return already
    const id = `retracting:${requestId}`
    toastManager.add({ id, type: 'loading', title: 'Taking the prompt back…', timeout: 0 })
    const taken = take().finally(() => settle(requestId, id))
    running.set(requestId, taken)
    return taken
  }
  return { once }
}

const takeBacks = createTakeBacks()

export function takeOut(
  wsId: string,
  chatId: string,
  message: QueuedMessage,
): Promise<string | null> {
  return takeBacks.once(message.requestId, () => takeBack(wsId, chatId, message, 'queued'))
}

async function remove(wsId: string, chatId: string, requestId: string): Promise<null> {
  try {
    await retractPrompt(wsId, chatId, requestId, 'queued')
  } catch (error) {
    if (!isNotFoundError(error)) return takeBackFailed(error)
  }
  letGo(chatId, requestId)
  return null
}

export function removeQueued(
  wsId: string,
  chatId: string,
  requestId: string,
): Promise<string | null> {
  return takeBacks.once(`${requestId}:remove`, () => remove(wsId, chatId, requestId))
}

function takeHeld(wsId: string, chatId: string, held: QueuedMessage): Promise<string | null> {
  const queue = chatStore.getState().feeds[chatId]?.facts.queue ?? []
  if (queue.some(isSame(held.requestId))) return takeOut(wsId, chatId, held)
  return takeBacks.once(held.requestId, () => takeBack(wsId, chatId, held, 'anywhere'))
}

export function retractNewest(wsId: string, chatId: string): Promise<string | null> | null {
  const feed = chatStore.getState().feeds[chatId]
  const target = feed ? newestRetractable(sendingOf(chatId), feed) : null
  if (!target) return null
  if (target.kind === 'stop') return stopTurn(wsId, chatId).then(() => null)
  if (target.kind === 'held') return takeHeld(wsId, chatId, target)
  const { item } = target
  return takeBacks.once(item.requestId, () => takeBackOnceAnswered(wsId, chatId, item))
}

export function stopTurn(wsId: string, chatId: string): Promise<void> {
  markStopping(chatId)
  return stopChat(wsId, chatId).catch((error: unknown) => {
    clearStopping(chatId)
    report(error, { action: 'Couldn’t stop the turn' })
  })
}

async function sendFromChat(wsId: string, chatId: string): Promise<void> {
  const hostId = chatHostOf(chatId)
  const chat = hostId ? entityOf(entityStore.getState(), 'chat', hostId, chatId) : undefined
  if (chat?.surface === 'terminal') await switchToNative(wsId, chatId)
  await sendQueued(wsId, chatId)
}

export function sendHeldQueue(wsId: string, chatId: string): Promise<void> {
  return sendFromChat(wsId, chatId).catch((error: unknown) =>
    report(error, { action: 'Couldn’t send the queued message' }),
  )
}
