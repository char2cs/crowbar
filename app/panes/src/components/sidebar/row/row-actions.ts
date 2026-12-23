import { readSelect, selectAgentChat } from '@/core/entities/selection/select'
import { resolveHomeRowScope } from '@/core/entities/selection/home-rows'
import { renameProject } from '@/lib/project/api'
import { renameChat } from '@/features/agent/api/chat/agent-chat-commands'
import { UNTITLED_CHAT_LABEL } from '@/core/entities/wire/chat/agent-chat'
import { report } from '@/lib/errors/report'
import { patchEntities } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { hostIdForProject } from '@/lib/host/host-resolve'

export async function performRenameChat(chatId: string, title: string): Promise<void> {
  const scope = resolveHomeRowScope(chatId)
  const chat = scope?.kind === 'chat' && readSelect((s) => selectAgentChat(s, chatId))
  if (!scope || !chat) return
  if ((chat.title || UNTITLED_CHAT_LABEL) === title) return
  const key = entityKey(hostIdForProject(scope.projectId), chatId)
  const undo = [
    patchEntities('thread', { [key]: { title } }),
    patchEntities('chat', { [key]: { title } }),
  ]
  try {
    await renameChat(scope.homeWorkspaceId, chatId, title)
  } catch (err) {
    undo.forEach((restore) => restore())
    report(err, { action: 'Failed to rename chat' })
  }
}

export async function performRenameProject(projectId: string, name: string): Promise<void> {
  try {
    await renameProject(projectId, name)
  } catch (err) {
    report(err, { action: 'Failed to rename project' })
  }
}
