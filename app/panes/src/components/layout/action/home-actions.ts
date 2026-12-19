import { openHomeChat } from './open-actions'
import type { NavigateFn } from './navigate-fn'
<<<<<<< HEAD:app/panes/src/components/layout/action/home-actions.ts
import { newDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import { newDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/components/layout/home-actions.ts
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
