import { useSyncExternalStore } from 'react'
import { KeyedFollower } from '@/core/stream/keyed-follower'
import { isHostListStalled, onHostStreamFailure } from '@/core/stream/stream'
import { hostSources } from '@/lib/host/host-sources'
import {
  hostUnavailability,
  isHostResolved,
  subscribeHostResolution,
  unreadHosts,
  type HostKey,
} from '@/lib/host/host-resolve'
import type { HostUnavailable } from '@/lib/host/availability/host-unavailable'

const isLost = (hostId: string) => {
  if (isHostListStalled(hostId)) return true
  const status = hostSources().statusOf(hostId)
  return status === 'down' || status === 'needs-repair' || status === 'update-required'
}

function paneUnavailability(key: HostKey): HostUnavailable | null {
  const final = hostUnavailability(key)
  if (final !== null || isHostResolved(key)) return final
  const awaited = unreadHosts()
  return awaited.length > 0 && awaited.every(isLost) ? 'host-unavailable' : null
}

function followStreamFailures(onChange: () => void): () => void {
  const streams = new KeyedFollower((hostId) => onHostStreamFailure(hostId, onChange))
  const follow = () => streams.set(hostSources().hostIds())
  follow()
  const stopHosts = hostSources().subscribeHosts(follow)
  return () => {
    stopHosts()
    streams.stop()
  }
}

function subscribe(onChange: () => void): () => void {
  const stops = [
    subscribeHostResolution(onChange),
    hostSources().subscribeStatuses(onChange),
    followStreamFailures(onChange),
  ]
  return () => stops.forEach((stop) => stop())
}

export function useHostUnavailable(key: HostKey | null): HostUnavailable | null {
  return useSyncExternalStore(subscribe, () => (key === null ? null : paneUnavailability(key)))
}
