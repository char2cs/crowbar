import { daemonChanges, noteDaemonChange } from '@/lib/transport/daemon-changes'
import { ApiError } from '@/lib/errors/api-error'
import { UNREACHED } from '@/lib/errors/report'
import { UnreachableError } from '@/lib/errors/user-facing-error'
import { reportDaemonRefusal } from '@/lib/ws/connection-store'
import { isTauri } from '@/lib/crowbar-bridge'
import { inShell } from '@/lib/ws/in-shell'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { hasLocalDaemon } from '@/features/hosts/lib/local-daemon'
import { LOCAL_HOST } from '@/features/hosts/types'
import { HostNotConfiguredError } from '@/lib/api/host-not-configured-error'
import { PROXY_HEADER, proxyMarkerError } from '@/lib/api/errors'
import type { RetryConfig } from '@/lib/api/retry-config'
import { routeToHost } from '@/lib/api/host-route'

function localApiBase(): string {
  const crowbar = (window as unknown as { __CROWBAR__?: { api?: string } }).__CROWBAR__
  return crowbar?.api ?? import.meta.env.VITE_API_URL ?? ''
}

export function apiBaseFor(hostId: string): string {
  if (hostId === LOCAL_HOST.id) return localApiBase()
  if (!isTauri() && !inShell()) {
    throw new Error(`remote host "${hostId}" is only reachable from the desktop app`)
  }
  const known = useHostConfigStore.getState().hosts.some((h) => h.id === hostId)
  if (!known) throw new HostNotConfiguredError(hostId)
  return `crowbar://${hostId}`
}

export function apiUrl(path: string): string {
  const target = routeToHost(path)
  return `${apiBaseFor(target.hostId)}${target.path}`
}

const DEFAULT_RETRY: RetryConfig = { attempts: 8, baseDelayMs: 100, maxDelayMs: 1000 }

const HTTP_SERVICE_UNAVAILABLE = 503
const HTTP_NO_CONTENT = 204

const defaultSleep = (ms: number): Promise<void> => new Promise((r) => setTimeout(r, ms))

function isIdempotentRead(init?: RequestInit): boolean {
  const method = init?.method?.toUpperCase()
  return method === undefined || method === 'GET'
}

interface RetryPlan {
  maxAttempts: number
  retry: RetryConfig
  failure: (err: unknown) => unknown
}

type Outcome = { response: Response } | { error: unknown }

async function attemptFetch(url: string, init?: RequestInit): Promise<Outcome> {
  try {
    return { response: await fetch(url, init) }
  } catch (error) {
    return { error }
  }
}

async function fetchWithRetry(
  url: string,
  init: RequestInit | undefined,
  plan: RetryPlan,
): Promise<Response> {
  const { maxAttempts, retry } = plan
  const sleep = retry.sleep ?? defaultSleep
  for (let attempt = 1; ; attempt++) {
    const outcome = await attemptFetch(url, init)
    if ('response' in outcome) return outcome.response
    if (attempt >= maxAttempts) throw plan.failure(outcome.error)
    await sleep(Math.min(retry.maxDelayMs, retry.baseDelayMs * 2 ** (attempt - 1)))
  }
}

async function refusalOf(res: Response, hostId: string): Promise<ApiError> {
  const proxied = proxyMarkerError(res.headers?.get(PROXY_HEADER), hostId, res.status)
  if (proxied) return proxied
  const errorBody = await parseBody(res)
  if (errorBody === null) {
    return new ApiError(
      `${res.status} ${res.statusText}`,
      res.status,
      'internal',
      undefined,
      hostId,
    )
  }
  const refusal = new ApiError(
    errorBody.error ?? `${res.status} ${res.statusText}`,
    res.status,
    typeof errorBody.code === 'string' ? errorBody.code : undefined,
    errorBody.data,
    hostId,
  )
  reportDaemonRefusal(refusal.problem)
  return refusal
}

function planFor(init: RequestInit | undefined, retry: RetryConfig): RetryPlan {
  if (!isIdempotentRead(init)) {
    noteDaemonChange()
    return { maxAttempts: 1, retry, failure: writeFailure }
  }
  return { maxAttempts: Math.max(1, retry.attempts), retry, failure: readFailure }
}

export async function apiFetchRaw(
  path: string,
  init?: RequestInit,
  retry: RetryConfig = DEFAULT_RETRY,
  hostId?: string,
): Promise<Response> {
  const target = routeToHost(path, hostId)
  if (target.hostId === LOCAL_HOST.id && !hasLocalDaemon()) {
    throw new ApiError(
      'this install has no local daemon',
      HTTP_SERVICE_UNAVAILABLE,
      'daemon_unavailable',
      undefined,
      target.hostId,
    )
  }
  const plan = planFor(init, retry)
  const res = await fetchWithRetry(`${apiBaseFor(target.hostId)}${target.path}`, init, plan)
  if (!res.ok) throw await refusalOf(res, target.hostId)
  return res
}

const ANSWER_LOST =
  'The connection dropped, so the change may or may not have been applied. Check before trying again.'

function unreachableWith(message: string, err: unknown): unknown {
  if (!(err instanceof TypeError)) return err
  return new UnreachableError(message, { cause: err })
}

const readFailure = (err: unknown): unknown => unreachableWith(UNREACHED, err)

const writeFailure = (err: unknown): unknown => unreachableWith(ANSWER_LOST, err)

interface EnvelopeBody {
  success?: boolean
  error?: string
  code?: unknown
  data?: unknown
}

interface Envelope {
  status: number
  statusText: string
  body: EnvelopeBody | null
}

async function parseBody(res: Response): Promise<EnvelopeBody | null> {
  try {
    return (await res.json()) as EnvelopeBody
  } catch {
    return null
  }
}

async function readEnvelope(res: Response): Promise<Envelope> {
  const body = res.status === HTTP_NO_CONTENT ? null : await parseBody(res)
  return { status: res.status, statusText: res.statusText, body }
}

const readsInFlight = new Map<string, { changes: number; envelope: Promise<Envelope> }>()

async function sharedRead(path: string, retry: RetryConfig, hostId: string): Promise<Envelope> {
  const key = `${hostId}:${path}`
  const held = readsInFlight.get(key)
  if (held && held.changes === daemonChanges()) return structuredClone(await held.envelope)
  const envelope = apiFetchRaw(path, undefined, retry, hostId).then(readEnvelope)
  const entry = { changes: daemonChanges(), envelope }
  readsInFlight.set(key, entry)
  const release = () => {
    if (readsInFlight.get(key) === entry) readsInFlight.delete(key)
  }
  envelope.then(release, release)
  return envelope
}

export async function apiFetch<T>(
  path: string,
  init?: RequestInit,
  retry: RetryConfig = DEFAULT_RETRY,
  hostId?: string,
): Promise<T> {
  const target = routeToHost(path, hostId)
  const { status, statusText, body } =
    init === undefined
      ? await sharedRead(target.path, retry, target.hostId)
      : await readEnvelope(await apiFetchRaw(target.path, init, retry, target.hostId))
  if (body === null) {
    return undefined as T
  }
  if (!body.success) {
    throw new ApiError(
      body.error ?? `${status} ${statusText}`,
      status,
      typeof body.code === 'string' ? body.code : undefined,
      body.data,
      target.hostId,
    )
  }
  return body.data as T
}
