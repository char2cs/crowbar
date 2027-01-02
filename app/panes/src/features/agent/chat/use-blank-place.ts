import { useContext, useState } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { ToldEmpty } from '@/features/agent/chat/told-empty'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { useChatHost } from '@/lib/host/host-resolve'

interface ChatSoFar {
  status: ChatFeed['status'] | undefined
  nothingYet: boolean
}

function useKnownEmpty(chatId: string): boolean {
  const told = useContext(ToldEmpty)
  const hostId = useChatHost(chatId)
  const listed = useStore(entityStore, (s) => {
    const thread = hostId ? entityOf(s, 'thread', hostId, chatId) : undefined
    return thread?.state === 'ready' && !thread.lastTurn
  })
  return told ?? listed
}

export function useBlankPlace(chatId: string, { status, nothingYet }: ChatSoFar): boolean {
  const knownEmpty = useKnownEmpty(chatId)
  const [stood] = useState(() => status !== 'live' && !knownEmpty)
  return nothingYet && !stood && (knownEmpty || status === 'live')
}
