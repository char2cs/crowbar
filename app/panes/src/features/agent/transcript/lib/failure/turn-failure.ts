import type { FailureInput } from '@/features/agent/transcript/lib/failure/failure-input'
import type { FailureKind } from '@/features/agent/transcript/lib/failure/failure-kind'

export interface TurnFailure {
  kind: FailureKind
  headline: string
  hint?: string
  tag: string
}

const AUTH = 'auth'
const LIMIT = 'limit'
const OVERLOADED = 'overloaded'
const OTHER = 'other'
const MS_PER_MINUTE = 60_000
const MINUTES_PER_HOUR = 60
const KINDS: readonly FailureKind[] = [AUTH, LIMIT, OVERLOADED]
const ANOTHER_MODEL = 'Another model can keep going now.'
const SENTENCE_END = /[.!?](?=\s+[A-Z0-9])/

function failureKindOf(named: string | undefined): FailureKind {
  return KINDS.find((kind) => kind === named) ?? OTHER
}

function untilLabel(ms: number): string {
  const minutes = Math.max(1, Math.round(ms / MS_PER_MINUTE))
  if (minutes < MINUTES_PER_HOUR) return `${minutes}m`
  const rest = minutes % MINUTES_PER_HOUR
  const hours = Math.floor(minutes / MINUTES_PER_HOUR)
  return rest === 0 ? `${hours}h` : `${hours}h ${rest}m`
}

const isUpcoming = (resetsAt: Date | undefined, now: Date): resetsAt is Date =>
  resetsAt !== undefined && !Number.isNaN(resetsAt.getTime()) && resetsAt > now

function limitHint(resetsAt: Date | undefined, now: Date): string {
  if (!isUpcoming(resetsAt, now)) return ANOTHER_MODEL
  const clock = resetsAt.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
  return `Resets at ${clock}, in ${untilLabel(resetsAt.getTime() - now.getTime())}. ${ANOTHER_MODEL}`
}

const capitalised = (text: string) => text.charAt(0).toUpperCase() + text.slice(1)

const authFailure = (name: string): TurnFailure => ({
  kind: AUTH,
  headline: `Signed out of ${name}`,
  hint: 'Sign in again to continue.',
  tag: `Stopped · signed out of ${name}`,
})

const limitFailure = (resetsAt: string | undefined, now: Date): TurnFailure => ({
  kind: LIMIT,
  headline: 'Usage limit reached',
  hint: limitHint(resetsAt ? new Date(resetsAt) : undefined, now),
  tag: 'Stopped · usage limit reached',
})

const overloadedFailure = (name: string): TurnFailure => ({
  kind: OVERLOADED,
  headline: `${capitalised(name)} is busy right now`,
  hint: 'Try again in a moment. Nothing was lost.',
  tag: `${capitalised(name)} was busy · this turn did not finish`,
})

function otherFailure(name: string): TurnFailure {
  const headline = `${capitalised(name)} had a problem on its side`
  return {
    kind: OTHER,
    headline,
    hint: 'Try again. Nothing was lost.',
    tag: `Stopped · ${headline}`,
  }
}

export function describeFailure({
  kind,
  provider = 'the agent',
  resetsAt,
  now = new Date(),
}: FailureInput): TurnFailure {
  const name = provider || 'the agent'
  switch (failureKindOf(kind)) {
    case AUTH:
      return authFailure(name)
    case LIMIT:
      return limitFailure(resetsAt, now)
    case OVERLOADED:
      return overloadedFailure(name)
    default:
      return otherFailure(name)
  }
}

export function warningHeadline(detail = ''): { text: string; rest?: string } {
  const said = detail.trim()
  const end = said.search(SENTENCE_END)
  if (end < 0) return { text: said }
  return { text: said.slice(0, end + 1), rest: said.slice(end + 1).trim() }
}
