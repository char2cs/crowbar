import { classifyHostFailure } from '@/features/hosts/lib/failure/classify-host-failure'
import { hostFailureKind } from '@/lib/api/errors'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { getOrCreateHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import type { ApiError } from '@/lib/errors/problem/api-error'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'

export function reportHostFailure(err: unknown): void {
  if (hostFailureKind(err) === null) return
  const { hostId } = err as ApiError
  if (!hostId || hostId === LOCAL_HOST.id) return
  if (!useHostConfigStore.getState().hosts.some((host) => host.id === hostId)) return
  getOrCreateHostRuntime(hostId).getState().setStatus(classifyHostFailure(err))
}

function reportNewFailures(
  failures: Record<string, ApiError>,
  counted: Record<string, ApiError>,
): void {
  for (const [endpoint, failure] of Object.entries(failures)) {
    if (counted[endpoint] !== failure) reportHostFailure(failure)
  }
}

export function followStreamFailures(): () => void {
  reportNewFailures(useConnectionStore.getState().failures, {})
  return useConnectionStore.subscribe((state, prev) => {
    if (state.failures !== prev.failures) reportNewFailures(state.failures, prev.failures)
  })
}
