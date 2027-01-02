import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'

const QUEUE = 'queue'
const HOLD = 'hold'

const FAILURES = [
  'not_acknowledged',
  'runner_exited',
  'daemon_restart',
  'delivery_failed',
  'session_lost',
  'not_started',
]

export function isQueued(fold: FeedFold, requestId: string): boolean {
  return fold.facts.queue.some((message) => message.requestId === requestId)
}

export function applyPromptQueued(fold: FeedFold, row: LedgerRow<'prompt_queued'>) {
  const { requestId, text, retryOf, first } = row.body
  if (isQueued(fold, requestId)) return
  const { queue } = fold.facts
  const message = { requestId, text, retryOf }
  fold.set(QUEUE, first ? [message, ...queue] : [...queue, message])
}

export function applyQueue(fold: FeedFold, row: LedgerRow<'queue'>) {
  const { phase, requestId, reason, detail } = row.body
  const held = phase === 'held' && fold.facts.queue.length > 0
  fold.set(HOLD, held ? { requestId, reason, detail } : null)
}

export function leaveQueue(fold: FeedFold, requestId: string) {
  if (!isQueued(fold, requestId)) return
  const left = fold.facts.queue.filter((message) => message.requestId !== requestId)
  fold.set(QUEUE, left)
  if (left.length === 0) fold.set(HOLD, null)
  endHoldFor(fold, requestId)
}

export function endHoldFor(fold: FeedFold, requestId: string | undefined) {
  if (requestId && fold.facts.hold?.requestId === requestId) fold.set(HOLD, null)
}

export function holdBehind(fold: FeedFold, requestId: string, reason: string) {
  const { queue, hold } = fold.facts
  const canHold = !hold && queue.length > 0
  if (!canHold || !FAILURES.includes(reason)) return
  fold.set(HOLD, { requestId, reason })
}
