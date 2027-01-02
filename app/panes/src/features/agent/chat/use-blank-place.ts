import { useState } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { useChatHost } from '@/lib/host/host-resolve'

interface ChatSoFar {
  status: ChatFeed['status'] | undefined
  nothingYet: boolean
}

function useListedEmpty(chatId: string): boolean {
  const hostId = useChatHost(chatId)
  return useStore(entityStore, (s) => {
    const thread = hostId ? entityOf(s, 'thread', hostId, chatId) : undefined
    return thread?.state === 'ready' && !thread.lastTurn
  })
}

export function useBlankPlace(chatId: string, { status, nothingYet }: ChatSoFar): boolean {
  const listedEmpty = useListedEmpty(chatId)
  const [stood] = useState(() => status !== 'live' && !listedEmpty)
  return nothingYet && !stood && (listedEmpty || status === 'live')
}
