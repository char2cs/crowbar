import { useMemo } from 'react'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { joinsQueue, momentsOf, takesMidTurn } from '@/features/agent/stores/sending/sending'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import {
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { useChatHost } from '@/lib/host/host-resolve'

const NO_SENDING: SendingItem[] = []

interface InFlight {
  rows: SendingItem[]
  queueing: SendingItem[]
}

export function useInFlight(chatId: string): InFlight {
  const hostId = useChatHost(chatId)
  const providerId = useChatField(chatId, (c) => c?.activeProviderId)
  const asking = useChatField(chatId, (c) => c?.terminalWait !== undefined)
  const moments = useAgentProvidersStore((s) => momentsOf(providersOf(s, hostId), providerId))
  const items = useChatStore((s) => s.sending[chatId] ?? NO_SENDING)
  const joins = useChatStore((s) => asking || joinsQueue(s.feeds[chatId], moments))
  return useMemo(() => {
    const ahead = takesMidTurn(moments) ? items.length : 1
    const shown = joins ? 0 : ahead
    return { rows: items.slice(0, shown), queueing: items.slice(shown) }
  }, [items, joins, moments])
}
