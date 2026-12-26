import { hostSources } from '@/lib/host/host-sources'
import { ApiError } from '@/lib/errors/problem/api-error'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

export const HOST_OUTDATED_MESSAGE = 'Update Crowbar on this host'

const HTTP_UPGRADE_REQUIRED = 426
const OUTDATED = 'update-required'
const UNANSWERED: readonly (string | undefined)[] = [undefined, 'unknown', 'probing']

function isUngreeted(hostId: string): boolean {
  if (hostId === LOCAL_HOST_ID) return false
  const sources = hostSources()
  return sources.hostIds().includes(hostId) && UNANSWERED.includes(sources.statusOf(hostId))
}

function followHosts(onChange: () => void): () => void {
  const sources = hostSources()
  const stops = [sources.subscribeStatuses(onChange), sources.subscribeHosts(onChange)]
  return () => stops.forEach((stop) => stop())
}

interface Waiting {
  answered: () => void
  cancelled: (why: unknown) => void
}

function holdUntilGreeted(
  hostId: string,
  signal: AbortSignal | null | undefined,
  { answered, cancelled }: Waiting,
): void {
  const check = () => {
    if (isUngreeted(hostId)) return
    release()
    answered()
  }
  const cancel = () => {
    release()
    cancelled(signal?.reason)
  }
  const stop = followHosts(check)
  const release = () => {
    stop()
    signal?.removeEventListener('abort', cancel)
  }
  signal?.addEventListener('abort', cancel, { once: true })
}

export function pendingGreeting(hostId: string, signal?: AbortSignal | null): Promise<void> | null {
  if (!isUngreeted(hostId)) return null
  if (signal?.aborted) return Promise.reject(signal.reason)
  return new Promise((answered, cancelled) => {
    holdUntilGreeted(hostId, signal, { answered, cancelled })
  })
}

export function refuseOutdated(hostId: string): void {
  if (hostId === LOCAL_HOST_ID || hostSources().statusOf(hostId) !== OUTDATED) return
  throw new ApiError(HOST_OUTDATED_MESSAGE, HTTP_UPGRADE_REQUIRED, undefined, { hostId })
}

export function onHostOutdated(hostId: string, listener: () => void): () => void {
  const read = () => hostSources().statusOf(hostId) === OUTDATED
  let was = read()
  return hostSources().subscribeStatuses(() => {
    const now = read()
    if (now && !was) listener()
    was = now
  })
}
