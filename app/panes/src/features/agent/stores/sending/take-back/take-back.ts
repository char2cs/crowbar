import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { chatHostOf } from '@/lib/host/host-resolve'
import { report } from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'
import {
  retractPrompt,
  sendQueued,
  stopChat,
  switchToNative,
} from '@/features/agent/api/chat/agent-chat-commands'
import type { RetractReach } from '@/features/agent/api/chat/retract-reach'
import type { RetractAnswer } from '@/features/agent/api/choice/retract-answer'
import { chatStore } from '@/features/agent/stores/chat-store'
import { clearStopping, markStopping } from '@/features/agent/stores/feed/feed-folds'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { mintRequestId } from '@/features/agent/stores/sending/mint-request-id'
import { answerTo, sendingOf, takeUnsent } from '@/features/agent/stores/sending/prompt-sender'
import { isOutcomeUnknown, isRecorded } from '@/features/agent/stores/sending/sending'
import {
  newestRetractable,
  promptSpoke,
} from '@/features/agent/stores/sending/take-back/newest-retractable'
import { closeOwed, notTaken } from '@/features/agent/stores/sending/take-back/not-taken'
import { flights } from '@/features/agent/stores/sending/unanswered/flights'
import { savedSend, saveSend } from '@/features/agent/stores/sending/unanswered/saved-sends'

interface TakeBack {
  message: QueuedMessage
  reach: RetractReach
  isKept: boolean
}

const isSame = (requestId: string) => (send: QueuedMessage) => send.requestId === requestId

const sendingHere = (chatId: string, requestId: string) => sendingOf(chatId).find(isSame(requestId))

function onTaken(chatId: string, requestId: string, answer: RetractAnswer): string | null {
  const spoke = promptSpoke(chatStore.getState().feeds[chatId], requestId)
  const isSpent = answer.state === 'interrupted' && spoke
  const held = closeOwed(chatId, requestId)
  return held && !isSpent ? answer.text : null
}

async function takeBack(wsId: string, chatId: string, asked: TakeBack): Promise<string | null> {
  const { message, reach, isKept } = asked
  const { requestId, text } = message
  const before = savedSend(chatId, requestId)
  const own = before ?? sendingHere(chatId, requestId)
  const id = before?.takeBack?.id ?? mintRequestId()
  saveSend(chatId, { requestId, text, wsId, ...own, takeBack: { id, isKept }, busy: true })
  const request = { requestId, takeBack: id, reach }
  try {
    const ask = () => retractPrompt(wsId, chatId, request)
    return onTaken(chatId, requestId, await flights.during(requestId, ask))
  } catch (error) {
    return notTaken(chatId, { requestId, before, isOwn: own !== undefined }, error)
  }
}

async function takeBackOnceAnswered(
  wsId: string,
  chatId: string,
  message: QueuedMessage,
): Promise<string | null> {
  const failure = await answerTo(message.requestId)
  if (sendingHere(chatId, message.requestId)?.unsent) return takeUnsent(chatId, message.requestId)
  const wasRefused = failure && !isRecorded(failure) && !isOutcomeUnknown(failure)
  if (wasRefused) return null
  return takeBack(wsId, chatId, { message, reach: 'anywhere', isKept: true })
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
  return { once, has: (requestId: string) => running.has(requestId) }
}

const takeBacks = createTakeBacks()

export function takeOut(
  wsId: string,
  chatId: string,
  message: QueuedMessage,
): Promise<string | null> {
  return takeBacks.once(message.requestId, () =>
    takeBack(wsId, chatId, { message, reach: 'queued', isKept: true }),
  )
}

function giveUpText(chatId: string, requestId: string): void {
  const asked = savedSend(chatId, requestId)
  if (!asked?.takeBack) return
  saveSend(chatId, { ...asked, takeBack: { ...asked.takeBack, isKept: false } })
}

export function removeQueued(
  wsId: string,
  chatId: string,
  message: QueuedMessage,
): Promise<string | null> {
  const { requestId } = message
  if (takeBacks.has(requestId)) giveUpText(chatId, requestId)
  return takeBacks.once(requestId, () =>
    takeBack(wsId, chatId, { message, reach: 'queued', isKept: false }),
  )
}

function takeHeld(wsId: string, chatId: string, held: QueuedMessage): Promise<string | null> {
  const queue = chatStore.getState().feeds[chatId]?.facts.queue ?? []
  if (queue.some(isSame(held.requestId))) return takeOut(wsId, chatId, held)
  return takeBacks.once(held.requestId, () =>
    takeBack(wsId, chatId, { message: held, reach: 'anywhere', isKept: true }),
  )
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
