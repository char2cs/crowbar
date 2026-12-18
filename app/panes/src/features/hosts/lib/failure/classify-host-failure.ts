import { hostFailureKind } from '@/lib/api/errors'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'

export function classifyHostFailure(err: unknown): Extract<HostStatus, 'down' | 'needs-repair'> {
  const kind = hostFailureKind(err)
  return kind === 'identity-changed' || kind === 'refused' ? 'needs-repair' : 'down'
}
