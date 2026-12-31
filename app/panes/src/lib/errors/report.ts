import { hostFailureKind } from '@/lib/api/errors'
import { hostFailureReporting } from '@/lib/errors/host-failure-reporting'
import { ApiError } from '@/lib/errors/problem/api-error'
import { OperationFailedError } from '@/lib/errors/operation-failed-error'
import { problemOf } from '@/lib/errors/problem/problem'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { UnreachableError } from '@/lib/errors/unreachable-error'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { toastManager } from '@/lib/interaction/toast-manager'
import { reportDaemonRefusal } from '@/lib/ws/connection/connection-store'

interface BackgroundContext {
  action: string
}

interface ReportContext extends BackgroundContext {
  fallback?: string
}

const CANCELLED = 'cancelled'
const SHOWN = 'shown'
const OFFLINE = 'offline'
const STALE = 'stale'
const UNEXPECTED = 'unexpected'

type FailureClass =
  typeof CANCELLED | typeof SHOWN | typeof OFFLINE | typeof STALE | typeof UNEXPECTED

const UNEXPLAINED = 'Something went wrong — details are in the log'

export const UNREACHED = 'Crowbar could not reach the daemon — try again.'

const OFFLINE_CODES: readonly ProblemCode[] = ['daemon_unavailable', 'host_unreachable']

function isOfflineCode(code: ProblemCode): boolean {
  return OFFLINE_CODES.includes(code)
}

function isCancellation(error: unknown): boolean {
  if (!(error instanceof Error) && !(error instanceof DOMException)) return false
  return error.name === 'AbortError' || error.name === 'Canceled'
}

function classify(error: unknown): FailureClass {
  if (isCancellation(error)) return CANCELLED
  if (error instanceof OperationFailedError) return SHOWN
  if (error instanceof UnreachableError || hostFailureKind(error) !== null) return OFFLINE
  if (!(error instanceof ApiError)) return UNEXPECTED
  if (isOfflineCode(error.problem.code)) return OFFLINE
  return error.problem.code === 'not_found' ? STALE : UNEXPECTED
}

export function isOffline(error: unknown): boolean {
  return classify(error) === OFFLINE
}

function isWorded(error: unknown): error is Error {
  return (
    error instanceof ApiError ||
    error instanceof OperationFailedError ||
    error instanceof UserFacingError
  )
}

export function userWords(error: unknown, fallback?: string): string | undefined {
  if (isWorded(error)) return problemOf(error).message
  return error instanceof Error ? UNEXPLAINED : fallback
}

export function report(error: unknown, context: ReportContext): void {
  const kind = classify(error)
  if (kind === CANCELLED || kind === SHOWN) return
  if (reportDaemonRefusal(problemOf(error))) return
  const hostWords = hostFailureReporting().words(error)
  const unexplainedFailure = hostWords === null && error instanceof Error && !isWorded(error)
  if (unexplainedFailure) {
    console.error(`${context.action}:`, error)
  }
  const description = hostWords ?? userWords(error, context.fallback)
  toastManager.add({ id: context.action, type: 'error', title: context.action, description })
}

export function reportBackground(error: unknown, context: BackgroundContext): void {
  if (reportDaemonRefusal(problemOf(error))) return
  hostFailureReporting().note(error)
  if (classify(error) === UNEXPECTED) console.error(`${context.action}:`, error)
}

export function installGlobalReporting(target: Window = window): () => void {
  const onRejection = (event: Event) => {
    event.preventDefault()
    reportBackground((event as PromiseRejectionEvent).reason, { action: 'Unhandled rejection' })
  }
  target.addEventListener('unhandledrejection', onRejection)
  return () => target.removeEventListener('unhandledrejection', onRejection)
}
