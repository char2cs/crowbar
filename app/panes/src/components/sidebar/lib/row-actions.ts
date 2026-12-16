import { readSelect, selectRepos } from '@/core/entities/select'
import type { Repo } from '@/core/entities/repo-types'
import { renameProject } from '@/lib/api'
import { renameChat } from '@/features/agent/api/agent-chat-commands'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat-label'
import { report } from '@/lib/errors/report'

function scopedWorkspaceIdOf(repo: Repo): string | undefined {
  return repo.defaultWorkspaceId ?? repo.workspaces[0]?.id
}

export async function performRenameChat(chatId: string, title: string): Promise<void> {
  const repo = readSelect(selectRepos).find((r) => r.chats?.some((c) => c.id === chatId))
  const chat = repo?.chats?.find((c) => c.id === chatId)
  if (!repo || !chat) return
  if ((chat.title || UNTITLED_CHAT_LABEL) === title) return
  const wsId = scopedWorkspaceIdOf(repo)
  if (!wsId) return
  try {
    await renameChat(wsId, chatId, title)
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
