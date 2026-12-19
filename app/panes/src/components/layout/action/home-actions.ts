import { openHomeChat } from './open-actions'
import type { NavigateFn } from './navigate-fn'
import { newDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { IS_MOBILE } from '@/lib/bridge/platform'
import { startThread, startingProvider } from './thread-create'

export function handleCreateHomeThread(
  projectId: string,
  homeWorkspaceId: string,
  navigate: NavigateFn,
): Promise<void> {
  if (IS_MOBILE || createSurfaceFor(startingProvider(projectId)) !== 'terminal') {
    return openHomeChat(projectId, homeWorkspaceId, newDraftChatId(), navigate)
  }
  return startThread({
    inFlightKey: `thread:home:${homeWorkspaceId}`,
    projectId,
    workspaceId: homeWorkspaceId,
    parentId: '',
    presentation: 'terminal',
    onCreated: (chatId) => openHomeChat(projectId, homeWorkspaceId, chatId, navigate),
  })
}
