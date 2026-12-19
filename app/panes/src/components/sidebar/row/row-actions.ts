import { readSelect, selectHomeTrees } from '@/core/entities/selection/select'
import { resolveHomeRowScope } from '@/core/entities/sidebar/home-rows'
import { renameProject } from '@/lib/project/api'
import { renameChat } from '@/features/agent/api/chat/agent-chat-commands'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import { report } from '@/lib/errors/report'

export async function performRenameChat(chatId: string, title: string): Promise<void> {
  const scope = resolveHomeRowScope(chatId)
  const chat =
    scope && readSelect(selectHomeTrees)[scope.projectId]?.chats.find((c) => c.id === chatId)
  if (!scope || !chat) return
  if ((chat.title || UNTITLED_CHAT_LABEL) === title) return
  try {
    await renameChat(scope.homeWorkspaceId, chatId, title)
  } catch (err) {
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
