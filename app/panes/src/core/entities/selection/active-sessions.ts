import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { chatViewOf } from '@/core/entities/sidebar/chat-views'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'

type Threads = EntityState['byKind']['thread']
type Chats = EntityState['byKind']['chat']
type Presence = EntityState['byKind']['presence']

function toActiveSession(key: string, data: AgentChat, presence: Presence): ActiveSession {
  return {
    hostId: splitHostKey(key).hostId,
    chatId: data.id,
    workspaceId: data.workspaceId,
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
  let memo:
    { threads: Threads; chats: Chats; presence: Presence; list: ActiveSession[] } | undefined
  return (s) => {
    const { thread: threads, chat: chats, presence } = s.byKind
    const same = memo?.threads === threads && memo.chats === chats && memo.presence === presence
    if (memo && same) return memo.list
    const list = [...new Set([...Object.keys(threads), ...Object.keys(chats)])]
      .flatMap((key) => {
        const { id } = splitHostKey(key)
        const view = chatViewOf({ id, thread: threads[key]?.data, chat: chats[key]?.data })
        return view.liveRunnerId ? [toActiveSession(key, view, presence)] : []
      })
      .sort(compareSessions)
    memo = { threads, chats, presence, list }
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
