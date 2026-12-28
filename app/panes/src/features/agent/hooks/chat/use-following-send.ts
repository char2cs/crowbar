import { useShallow } from 'zustand/react/shallow'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { followingASend, momentsOf } from '@/features/agent/stores/outbox/outbox'
import {
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { useChatHost } from '@/lib/host/host-resolve'

const NONE: string[] = []

function followingIn(state: ChatStoreState, chatId: string, moments: readonly PromptMoment[]) {
  const feed = state.feeds[chatId]
  const items = state.outbox[chatId]
  if (!items || feed?.status !== 'live') return NONE
  return followingASend(items, feed, moments)
}

export function useFollowingSend(chatId: string): string[] {
  const hostId = useChatHost(chatId)
  const providerId = useChatField(chatId, (c) => c?.activeProviderId)
  const asking = useChatField(chatId, (c) => c?.terminalWait !== undefined)
  const providers = useAgentProvidersStore((s) => providersOf(s, hostId))
  const moments = momentsOf(providers, providerId)
  return useChatStore(useShallow((s) => (asking ? NONE : followingIn(s, chatId, moments))))
}
