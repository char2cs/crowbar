import { useCallback, useSyncExternalStore } from 'react'
import { entityStore } from '@/core/entities/entity/entity-store'
import { isHostSynced } from '@/core/entities/selection/host-synced'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  chatHostOf,
  subscribeHostResolution,
  useChatHost,
  useResolvedHost,
} from '@/lib/host/host-resolve'
import { persistedHostOf } from '@/features/hosts/lib/placement/host-placements'

function cachedHost(wsId: string, chatId: string): string | null {
  const hostId =
    (wsId ? (persistedHostOf('thread', wsId) ?? persistedHostOf('space', wsId)) : null) ??
    persistedHostOf('thread', chatId)
  if (hostId === null) return null
  if (isHostSynced(entityStore.getState(), hostId)) return null
  if (hostId === LOCAL_HOST.id) return hasLocalDaemon() ? hostId : null
  return useHostConfigStore.getState().hosts.some((h) => h.id === hostId) ? hostId : null
}

export function useChatPaneHost(wsId: string, chatId: string): string | null {
  const resolved = useResolvedHost({ wsId })
  const subscribe = useCallback(
    (onChange: () => void) => subscribeHostResolution(wsId, onChange),
    [wsId],
  )
  const cached = useSyncExternalStore(subscribe, () => cachedHost(wsId, chatId))
  return resolved ?? cached
}

export function isChatRecalled(chatId: string): boolean {
  return cachedHost('', chatId) !== null
}

export function feedHostOf(chatId: string): string | null {
  return chatHostOf(chatId) ?? cachedHost('', chatId)
}

export function useFeedHost(chatId: string): string | null {
  const resolved = useChatHost(chatId)
  const subscribe = useCallback(
    (onChange: () => void) => subscribeHostResolution(undefined, onChange),
    [],
  )
  const cached = useSyncExternalStore(subscribe, () => cachedHost('', chatId))
  return resolved ?? cached
}
