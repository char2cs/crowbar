import { isHostIdentityChangedError, isHostUnreachableError } from '@/lib/api/errors'
import { ApiError } from '@/lib/errors/api-error'
import type { HostStatus } from '@/features/hosts/types/host-status'
const UNREACHABLE = 'unreachable'
const IDENTITY_CHANGED = 'identity-changed'
const REFUSED = 'refused'
const HTTP_UNAUTHORIZED = 401

type HostFailureKind = typeof UNREACHABLE | typeof IDENTITY_CHANGED | typeof REFUSED

export function hostFailureKind(err: unknown): HostFailureKind | null {
  if (isHostIdentityChangedError(err)) return IDENTITY_CHANGED
  if (isHostUnreachableError(err)) return UNREACHABLE
  return err instanceof ApiError && err.status === HTTP_UNAUTHORIZED ? REFUSED : null
}

export function classifyHostFailure(err: unknown): Extract<HostStatus, 'down' | 'needs-repair'> {
  const kind = hostFailureKind(err)
  return kind === IDENTITY_CHANGED || kind === REFUSED ? 'needs-repair' : 'down'
}
