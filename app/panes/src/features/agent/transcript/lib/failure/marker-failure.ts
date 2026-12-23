import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import type { FailureKind } from '@/features/agent/transcript/lib/failure/failure-kind'
import type { MarkerFailureContext } from '@/features/agent/transcript/lib/failure/marker-failure-context'
import type { NoticeTone } from '@/features/agent/transcript/lib/notice/notice-tone'
import { describeFailure } from '@/features/agent/transcript/lib/failure/turn-failure'

type FailureWay = 'retry' | 'sign-in' | 'switch-model' | 'new-conversation' | 'none'

export interface MarkerFailure {
  tone: NoticeTone
  headline: string
  hint?: string
  tag: string
  way: FailureWay
}

const DANGER = 'danger'
const WARN = 'warn'
const RETRY = 'retry'

export const stoppedByYou = (reason: string | undefined) =>
  reason === 'stopped' || reason === 'retracted'

const TONE: Record<FailureKind, NoticeTone> = {
  auth: WARN,
  overloaded: WARN,
  limit: 'limit',
  other: DANGER,
}

const WAY: Record<FailureKind, FailureWay> = {
  auth: 'sign-in',
  limit: 'switch-model',
  overloaded: RETRY,
  other: RETRY,
}

const capitalised = (text: string) => text.charAt(0).toUpperCase() + text.slice(1)

const sessionLost = (): MarkerFailure => ({
  tone: DANGER,
  headline: 'The session was lost',
  hint: 'Start a new conversation to keep going.',
  tag: 'Stopped · session lost',
  way: 'new-conversation',
})

function turnFailed(item: MarkerItem, context: MarkerFailureContext): MarkerFailure {
  const said = describeFailure({ kind: item.failureKind, ...context })
  return { tone: TONE[said.kind], way: WAY[said.kind], ...said }
}

function runnerExited(item: MarkerItem, provider: string | undefined): MarkerFailure | undefined {
  if (item.reason !== 'spawn_failed') return undefined
  const headline = `${capitalised(provider || 'the agent')} could not start`
  return {
    tone: DANGER,
    headline,
    hint: item.detail ?? 'Check that its CLI is installed.',
    tag: `Stopped · ${headline}${item.detail ? `: ${item.detail}` : ''}`,
    way: 'none',
  }
}

function turnInterrupted(item: MarkerItem): MarkerFailure | undefined {
  if (stoppedByYou(item.reason)) return undefined
  return {
    tone: WARN,
    headline: 'The turn was cut short',
    hint: 'What was said is kept. Try again to carry on.',
    tag: item.reason === 'provider_idle' ? 'Interrupted unexpectedly' : 'Interrupted',
    way: RETRY,
  }
}

export function markerFailure(
  item: MarkerItem,
  context: MarkerFailureContext = {},
): MarkerFailure | undefined {
  switch (item.marker) {
    case 'turn_failed':
      return turnFailed(item, context)
    case 'session_lost':
      return sessionLost()
    case 'runner_exited':
      return runnerExited(item, context.provider)
    case 'turn_interrupted':
      return turnInterrupted(item)
    default:
      return undefined
  }
}
