import {
  hydrateHostPlacements,
  startHostPlacementCache,
} from '@/features/hosts/lib/host-placements'
import { startHostStatus } from '@/features/hosts/lib/host-status'

export async function followChatHosts(): Promise<() => void> {
  await hydrateHostPlacements()
  const stopCache = startHostPlacementCache()
  const stopStatus = startHostStatus()
  return () => {
    stopStatus()
    stopCache()
  }
}
