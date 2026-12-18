import { useCallback, useSyncExternalStore } from 'react'
import { hostSources } from '@/lib/host/host-sources'
import {
  hostUnavailability,
  subscribeHostResolution,
  unplacedProject,
  unreadHosts,
  type HostKey,
} from '@/lib/host/host-resolve'
import type { HostUnavailable } from '@/lib/host/availability/host-unavailable'

function paneUnavailability(key: HostKey): HostUnavailable | null {
  const final = hostUnavailability(key)
  if (final !== null || unplacedProject(key) === null) return final
  const unreached = unreadHosts().every((hostId) => {
    const status = hostSources().statusOf(hostId)
    return status === 'down' || status === 'needs-repair'
  })
  return unreached ? 'host-unavailable' : null
}

export function useHostUnavailable(key: HostKey | null): HostUnavailable | null {
  const wsId = key?.wsId
  const subscribe = useCallback(
    (onChange: () => void) => {
      const stops = [
        subscribeHostResolution(wsId, onChange),
        hostSources().subscribeStatuses(onChange),
      ]
      return () => stops.forEach((stop) => stop())
    },
    [wsId],
  )
  return useSyncExternalStore(subscribe, () => (key === null ? null : paneUnavailability(key)))
}
