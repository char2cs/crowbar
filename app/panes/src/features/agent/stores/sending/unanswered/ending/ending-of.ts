import type { Ending } from '@/features/agent/stores/sending/unanswered/ending/ending'
import { ENDING } from '@/features/agent/stores/sending/unanswered/ending/endings'
import type { PromptOutcome } from '@/features/agent/api/prompt/prompt-outcome'
import type { PromptFact } from '@/features/agent/stores/prompt/prompt-fact'
import type { TurnFacts } from '@/features/agent/stores/prompt/turn-facts'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const UNKNOWN = 'unknown'
const RETRACTED = 'retracted'
const UNDER_WAY: readonly PromptOutcome['state'][] = ['waiting', 'pending', 'delivered']

const OUTCOME_OF: Record<PromptFact['state'], PromptOutcome['state']> = {
  pending: 'pending',
  delivered: 'delivered',
  settled: 'consumed',
  refused: 'failed',
  retried: 'failed',
  retracted: RETRACTED,
}

export function outcomeInFeed(
  { requestId, takeBack }: UnansweredSend,
  facts: TurnFacts | undefined,
): PromptOutcome | undefined {
  const fact = facts?.prompts[requestId]
  if (fact) return { state: OUTCOME_OF[fact.state], takeBack: takeBack?.id }
  const isQueued = facts?.queue.some((message) => message.requestId === requestId)
  return isQueued ? { state: 'waiting' } : undefined
}

export const isFinal = ({ state }: PromptOutcome) => !UNDER_WAY.includes(state)

function endingOfUnknown({ busy, retryOf, takeBack }: UnansweredSend): Ending {
  if (busy) return ENDING.stays
  const isDropped = takeBack ? !takeBack.isKept : retryOf !== undefined
  return isDropped ? ENDING.closes : ENDING.givesBack
}

export function endingOf(send: UnansweredSend, outcome: PromptOutcome): Ending {
  const { busy, takeBack } = send
  if (outcome.state === UNKNOWN) return endingOfUnknown(send)
  if (!takeBack) return ENDING.closes
  if (busy && !isFinal(outcome)) return ENDING.hides
  const isOurs = outcome.state === RETRACTED && outcome.takeBack === takeBack.id
  return isOurs && takeBack.isKept ? ENDING.givesBack : ENDING.closes
}
