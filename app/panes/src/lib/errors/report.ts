import { hostFailureKind } from '@/features/hosts/lib/classify-host-failure'
import { reportHostFailure } from '@/features/hosts/lib/host-failures'
import { hostFailureWords } from '@/features/hosts/lib/host-failure-notice'
import { ApiError } from '@/lib/errors/api-error'
import { OperationFailedError } from '@/lib/errors/operation-failed'
import { problemOf, type ProblemCode } from '@/lib/errors/problem'
import { UnreachableError, UserFacingError } from '@/lib/errors/user-facing-error'
import { toastManager } from '@/lib/toast-manager'
import { reportDaemonRefusal } from '@/lib/ws/connection-store'

interface BackgroundContext {
  action: string
}

interface ReportContext extends BackgroundContext {
  fallback?: string
}

type FailureClass = 'cancelled' | 'shown' | 'offline' | 'stale' | 'unexpected'

const UNEXPLAINED = 'Something went wrong — details are in the log'

export const UNREACHED = 'Crowbar could not reach the daemon — try again.'

const OFFLINE_CODES: ReadonlySet<ProblemCode> = new Set(['daemon_unavailable', 'host_unreachable'])

function isCancellation(error: unknown): boolean {
  if (!(error instanceof Error) && !(error instanceof DOMException)) return false
  return error.name === 'AbortError' || error.name === 'Canceled'
}

function classify(error: unknown): FailureClass {
  if (isCancellation(error)) return 'cancelled'
  if (error instanceof OperationFailedError) return 'shown'
  if (error instanceof UnreachableError || hostFailureKind(error) !== null) return 'offline'
  if (!(error instanceof ApiError)) return 'unexpected'
  if (OFFLINE_CODES.has(error.problem.code)) return 'offline'
  return error.problem.code === 'not_found' ? 'stale' : 'unexpected'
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
  if (kind === 'cancelled' || kind === 'shown') return
  if (reportDaemonRefusal(problemOf(error))) return
  const hostWords = hostFailureWords(error)
  if (hostWords === null && error instanceof Error && !isWorded(error)) {
    console.error(`${context.action}:`, error)
  }
  const description = hostWords ?? userWords(error, context.fallback)
  toastManager.add({ id: context.action, type: 'error', title: context.action, description })
}

export function reportBackground(error: unknown, context: BackgroundContext): void {
  if (reportDaemonRefusal(problemOf(error))) return
  reportHostFailure(error)
  if (classify(error) === 'unexpected') console.error(`${context.action}:`, error)
}

export function installGlobalReporting(target: Window = window): () => void {
  const onRejection = (event: Event) => {
    event.preventDefault()
    reportBackground((event as PromiseRejectionEvent).reason, { action: 'Unhandled rejection' })
  }
  target.addEventListener('unhandledrejection', onRejection)
  return () => target.removeEventListener('unhandledrejection', onRejection)
}
