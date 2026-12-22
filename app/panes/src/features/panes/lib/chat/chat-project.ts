import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { chatHostOf, resolvedHostOf } from '@/lib/host/host-resolve'
import { resolveChatWorkspaceId } from '@/features/panes/lib/chat/pane-chat-workspace'

function spaceOfThread(hostId: string, id: string): string | undefined {
  const s = entityStore.getState()
  return entityOf(s, 'thread', hostId, id)?.spaceId ?? entityOf(s, 'chat', hostId, id)?.spaceId
}

export function resolveChatProjectId(chatId: string, workspaceHint?: string | null): string | null {
  const hostId = chatHostOf(chatId)
  const spaceId = hostId ? spaceOfThread(hostId, chatId) : undefined
  if (spaceId) return spaceId
  const wsId = resolveChatWorkspaceId(chatId, workspaceHint)
  return wsId ? resolveWorkspaceProjectId(wsId) : null
}

function resolveWorkspaceProjectId(wsId: string): string | null {
  const hostId = resolvedHostOf({ wsId })
  if (!hostId) return null
  const s = entityStore.getState()
  if (entityOf(s, 'space', hostId, wsId)) return wsId
  return spaceOfThread(hostId, wsId) ?? entityOf(s, 'workspace', hostId, wsId)?.projectId ?? null
}
