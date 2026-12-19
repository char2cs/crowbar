import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
<<<<<<< HEAD:app/panes/src/core/entities/selection/active-sessions.ts
import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
=======
import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/active-sessions.ts

type Chats = EntityState['byKind']['chat']
type Chat = Chats[string]['data']
type Presence = EntityState['byKind']['presence']

function toActiveSession(key: string, data: Chat, presence: Presence): ActiveSession {
  return {
    hostId: splitHostKey(key).hostId,
    chatId: data.id,
    workspaceId: data.workspaceId ?? '',
    title: data.title || UNTITLED_CHAT_LABEL,
    viewers: presence[key]?.data.viewers ?? 0,
  }
}

function compareSessions(a: ActiveSession, b: ActiveSession): number {
  return (
    a.title.localeCompare(b.title) ||
    a.hostId.localeCompare(b.hostId) ||
    a.chatId.localeCompare(b.chatId)
  )
}

function memoizedActiveSessions(): (s: EntityState) => ActiveSession[] {
  let memo: { chats: Chats; presence: Presence; list: ActiveSession[] } | undefined
  return (s) => {
    const { chat: chats, presence } = s.byKind
    if (memo?.chats === chats && memo.presence === presence) return memo.list
    const list = Object.entries(chats)
      .flatMap(([key, { data }]) =>
        data.liveRunnerId ? [toActiveSession(key, data, presence)] : [],
      )
      .sort(compareSessions)
    memo = { chats, presence, list }
    return list
  }
}

const selectActiveSessions = memoizedActiveSessions()

export function viewersLabel(viewers: number): string {
  if (viewers === 0) return 'No viewers'
  return viewers === 1 ? '1 viewer' : `${viewers} viewers`
}

export function useActiveSessionList(): ActiveSession[] {
  return useStore(entityStore, useShallow(selectActiveSessions))
}
