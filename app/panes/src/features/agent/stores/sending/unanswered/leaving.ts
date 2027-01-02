import { HostNotConfiguredError } from '@/lib/api/host-not-configured-error'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import { chatHostOf, subscribeHostResolution } from '@/lib/host/host-resolve'
import { SpaceNotRecordedError } from '@/lib/workspace/space-not-recorded-error'
import { isLinkDown, useConnectionStore } from '@/lib/ws/connection/connection-store'

const BEFORE_LEAVING = [HostNotConfiguredError, HostNotResolvedError, SpaceNotRecordedError]

export const hasNotLeft = (error: unknown) =>
  BEFORE_LEAVING.some((reason) => error instanceof reason)

export function canLeave(chatId: string): boolean {
  const hostId = chatHostOf(chatId)
  return hostId !== null && !isLinkDown(hostId)
}

export function onWayOut(listener: () => void): () => void {
  const stops = [useConnectionStore.subscribe(listener), subscribeHostResolution(listener)]
  return () => stops.forEach((stop) => stop())
}
