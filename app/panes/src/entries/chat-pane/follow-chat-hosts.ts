import {
  hydrateHostPlacements,
  startHostPlacementCache,
} from '@/features/hosts/lib/placement/host-placements'
import type { ProbeScope } from '@/features/hosts/lib/probe/probe-scope'
import { feedHostOf } from '@/features/hosts/lib/placement/host-resolve-cached'
import { hostStatusOf, startHostStatus } from '@/features/hosts/lib/probe/host-status'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'
import { shownChats } from '@/features/panes/lib/chat/shown-chat-feeds'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { subscribeHostResolution } from '@/lib/host/host-resolve'

const UNSERVED: readonly HostStatus[] = ['down', 'needs-repair', 'update-required']

const SHOWN_CHAT_HOSTS: ProbeScope = {
  wants: (hostId) => {
    const status = hostStatusOf(hostId)
    if (UNSERVED.includes(status)) return true
    const held = shownChats().map(feedHostOf)
    return held.includes(hostId) || held.includes(null)
  },
  follow: (onChange) => {
    const stops = [windowPaneStore.subscribe(onChange), subscribeHostResolution(onChange)]
    return () => stops.forEach((stop) => stop())
  },
}

export async function followChatHosts(): Promise<() => void> {
  await hydrateHostPlacements()
  const stopCache = startHostPlacementCache()
  const stopStatus = startHostStatus(SHOWN_CHAT_HOSTS)
  return () => {
    stopStatus()
    stopCache()
  }
}
