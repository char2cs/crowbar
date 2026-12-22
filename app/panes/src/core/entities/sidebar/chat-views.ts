import type { LiveChat } from '@/core/entities/wire/chat'
import type { Thread } from '@/core/entities/wire/thread'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'

interface Parts {
  id: string
  thread?: Thread
  chat?: LiveChat
}

const NO_LIVE = {
  liveRunnerId: '',
  terminalSessionId: '',
  activeProviderId: '',
  version: 0,
  phase: 'dormant',
} as const

function placedBy(thread: Thread | undefined) {
  if (!thread) return { parentId: '', order: 0 }
  return { parentId: thread.parentThreadId || thread.folderId || '', order: thread.order }
}

function liveOf({ thread, chat }: Parts) {
  if (chat) return chat
  if (!thread) return NO_LIVE
  return {
    ...NO_LIVE,
    liveRunnerId: thread.liveRunnerId ?? '',
    activeProviderId: thread.provider,
  }
}

function join({ id, thread, chat }: Parts): AgentChat {
  const live: Partial<LiveChat> = liveOf({ id, thread, chat })
  return {
    id,
    workspaceId: id,
    title: thread?.title ?? chat?.title ?? '',
    liveRunnerId: live.liveRunnerId ?? '',
    terminalSessionId: live.terminalSessionId ?? '',
    surface: live.surface,
    activeProviderId: live.activeProviderId ?? '',
    working: chat?.working ?? thread?.state === 'running',
    createdAt: thread?.createdAt ?? chat?.createdAt ?? '',
    version: live.version ?? 0,
    phase: live.phase ?? 'dormant',
    ...placedBy(thread),
    model: live.model ?? '',
    effort: live.effort ?? '',
    launchModel: live.launchModel ?? '',
    launchEffort: live.launchEffort ?? '',
    permissionLevel: live.permissionLevel,
    terminalWait: live.terminalWait,
    pendingMove: live.pendingMove,
  }
}

const joined = new WeakMap<object, { other: object | undefined; view: AgentChat }>()

export function chatViewOf({ id, thread, chat }: Parts): AgentChat {
  const owner = thread ?? chat
  if (!owner) return join({ id })
  const other = thread ? chat : undefined
  const held = joined.get(owner)
  if (held && held.other === other && held.view.id === id) return held.view
  const view = join({ id, thread, chat })
  joined.set(owner, { other, view })
  return view
}
