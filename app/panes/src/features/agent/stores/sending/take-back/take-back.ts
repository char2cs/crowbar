import { ApiError, isNotFoundError } from '@/lib/errors/problem/api-error'
import { report } from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'
import { retractPrompt, sendQueued, stopChat } from '@/features/agent/api/chat/agent-chat-commands'
import { chatStore } from '@/features/agent/stores/chat-store'
import { clearStopping, markStopping } from '@/features/agent/stores/feed/feed-folds'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { answerTo, dropSending, sendingOf } from '@/features/agent/stores/sending/prompt-sender'
import { isRecorded } from '@/features/agent/stores/sending/sending'
import {
  newestRetractable,
  promptSpoke,
} from '@/features/agent/stores/sending/take-back/newest-retractable'

const CONFLICT_STATUS = 409
const WITH_PROVIDER = 'Its provider already has this prompt'

async function takeBack(
  wsId: string,
  chatId: string,
  { requestId, text }: QueuedMessage,
): Promise<string | null> {
  try {
    const answer = await retractPrompt(wsId, chatId, requestId)
    dropSending(chatId, requestId)
    const spoke = promptSpoke(chatStore.getState().feeds[chatId], requestId)
    return answer.state === 'interrupted' && spoke ? null : answer.text
  } catch (error) {
    if (!isNotFoundError(error)) return takeBackFailed(error)
    dropSending(chatId, requestId)
    return text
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
  if (failure && !isRecorded(failure)) return null
  return takeBack(wsId, chatId, message)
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
  return takeBacks.once(message.requestId, () => takeBack(wsId, chatId, message))
}

export function retractNewest(wsId: string, chatId: string): Promise<string | null> | null {
  const feed = chatStore.getState().feeds[chatId]
  const target = feed ? newestRetractable(sendingOf(chatId), feed) : null
  if (!target) return null
  if (target.kind === 'stop') return stopTurn(wsId, chatId).then(() => null)
  if (target.kind === 'held') return takeOut(wsId, chatId, target)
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

export function sendHeldQueue(wsId: string, chatId: string): Promise<void> {
  return sendQueued(wsId, chatId).catch((error: unknown) =>
    report(error, { action: 'Couldn’t send the queued message' }),
  )
}
