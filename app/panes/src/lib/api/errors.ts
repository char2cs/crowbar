import { ApiError } from '@/lib/errors/problem/api-error'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'

const HTTP_UNAUTHORIZED = 401
const HTTP_BAD_GATEWAY = 502
const HTTP_SERVICE_UNAVAILABLE = 503
export const PROXY_HEADER = 'x-crowbar-proxy'
const DAEMON_UNAVAILABLE_CODE = 'daemon_unavailable' satisfies ProblemCode
const HOST_UNREACHABLE_CODE = 'host_unreachable' satisfies ProblemCode
const HOST_IDENTITY_CHANGED_CODE = 'host_identity_changed' satisfies ProblemCode

function isHostUnreachableError(err: unknown): boolean {
  return err instanceof ApiError && err.problem.code === HOST_UNREACHABLE_CODE
}

function isHostIdentityChangedError(err: unknown): boolean {
  return err instanceof ApiError && err.problem.code === HOST_IDENTITY_CHANGED_CODE
}

type HostFailureKind = 'unreachable' | 'identity-changed' | 'refused'

export function hostFailureKind(err: unknown): HostFailureKind | null {
  if (isHostIdentityChangedError(err)) return 'identity-changed'
  if (isHostUnreachableError(err)) return 'unreachable'
  return err instanceof ApiError && err.status === HTTP_UNAUTHORIZED ? 'refused' : null
}

interface ProxyFailure {
  code: ProblemCode
  message: string
  status: number
}

function proxyFailure(marker: string): ProxyFailure | null {
  switch (marker) {
    case 'daemon-unavailable':
      return {
        code: DAEMON_UNAVAILABLE_CODE,
        message: 'the daemon is not running yet',
        status: HTTP_SERVICE_UNAVAILABLE,
      }
    case 'host-unreachable':
      return {
        code: HOST_UNREACHABLE_CODE,
        message: 'the remote host is unreachable',
        status: HTTP_SERVICE_UNAVAILABLE,
      }
    case 'host-identity-changed':
      return {
        code: HOST_IDENTITY_CHANGED_CODE,
        message: "this host's identity changed — its certificate no longer matches what was pinned",
        status: HTTP_BAD_GATEWAY,
      }
    default:
      return null
  }
}

export function proxyMarkerError(
  marker: string | null | undefined,
  hostId: string,
  status?: number,
): ApiError | null {
  const failure = marker ? proxyFailure(marker) : null
  if (!failure) return null
  return new ApiError(failure.message, status ?? failure.status, failure.code, { hostId })
}

const STREAM_MARKERS = ['host-unreachable', 'host-identity-changed']

export function streamFailureOf(err: unknown, hostId: string): ApiError | null {
  const text = err instanceof Error ? err.message : err
  if (typeof text !== 'string') return null
  const marker = STREAM_MARKERS.find((m) => text.startsWith(`${m}: `))
  return proxyMarkerError(marker, hostId)
}
