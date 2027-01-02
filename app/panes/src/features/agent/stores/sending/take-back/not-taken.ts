import { ApiError, isMissingRouteError, isNotFoundError } from '@/lib/errors/problem/api-error'
import { report } from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'
import { dropSending, failureOf } from '@/features/agent/stores/sending/prompt-sender'
import { isOutcomeUnknown } from '@/features/agent/stores/sending/sending'
import { hasNotLeft } from '@/features/agent/stores/sending/unanswered/leaving'
import { savedSend, saveSend } from '@/features/agent/stores/sending/unanswered/saved-sends'
import { leaveOpen } from '@/features/agent/stores/sending/unanswered/settling'
import { closeSend } from '@/features/agent/stores/sending/unanswered/unanswered'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const CONFLICT_STATUS = 409
const WITH_PROVIDER = {
  title: 'Its provider already has this prompt',
  description: 'Stop ends its turn.',
}
const TOO_OLD = {
  title: 'Crowbar on that computer is too old for this',
  description: 'Update it there to take back a message that waits.',
}

interface Asked {
  requestId: string
  before: UnansweredSend | null
  isOwn: boolean
}

export function closeOwed(chatId: string, requestId: string): UnansweredSend | null {
  dropSending(chatId, requestId)
  const held = closeSend(chatId, requestId)
  return held?.takeBack?.isKept ? held : null
}

const isConflict = (error: unknown): error is ApiError =>
  error instanceof ApiError && error.status === CONFLICT_STATUS

const isLost = (error: unknown) => !hasNotLeft(error) && isOutcomeUnknown(failureOf(error))

function undo(chatId: string, { requestId, before }: Asked): void {
  if (!before) return void closeSend(chatId, requestId)
  saveSend(chatId, before)
  leaveOpen(chatId, requestId)
}

function sayConflict({ problem }: ApiError): void {
  if (problem.code === 'prompt_with_provider') toastManager.add({ type: 'error', ...WITH_PROVIDER })
}

function onTooOld(chatId: string, asked: Asked): null {
  const isKept = savedSend(chatId, asked.requestId)?.takeBack?.isKept
  const isDismissed = asked.isOwn && isKept === false
  if (isDismissed) {
    closeOwed(chatId, asked.requestId)
    return null
  }
  toastManager.add({ type: 'error', ...TOO_OLD })
  undo(chatId, asked)
  return null
}

export function notTaken(chatId: string, asked: Asked, error: unknown): string | null {
  const { requestId, isOwn } = asked
  if (isConflict(error)) {
    sayConflict(error)
    closeOwed(chatId, requestId)
    return null
  }
  if (isMissingRouteError(error)) {
    return onTooOld(chatId, asked)
  }
  if (isNotFoundError(error)) {
    const held = closeOwed(chatId, requestId)
    return held && isOwn ? held.text : null
  }
  report(error, { action: 'Couldn’t take the prompt back' })
  if (isLost(error)) leaveOpen(chatId, requestId)
  if (!isLost(error)) undo(chatId, asked)
  return null
}
