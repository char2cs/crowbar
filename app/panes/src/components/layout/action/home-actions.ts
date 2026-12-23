import { openHomeChat } from './open-actions'
import type { NavigateFn } from './navigate-fn'
import { newDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { IS_MOBILE } from '@/lib/shell/platform'
import { startThread, startingProvider } from './thread-create'

async function openDraft(
  projectId: string,
  homeWorkspaceId: string,
  navigate: NavigateFn,
): Promise<void> {
  const draftId = newDraftChatId()
  await openHomeChat(projectId, homeWorkspaceId, draftId, navigate)
  windowPaneStore.getState().paneActions.holdDraftTarget(draftId, {
    spaceId: projectId,
    folderId: '',
    parentThreadId: '',
    mode: 'new',
  })
}

export function handleCreateHomeThread(
  projectId: string,
  homeWorkspaceId: string,
  navigate: NavigateFn,
): Promise<void> {
  if (IS_MOBILE || createSurfaceFor(startingProvider(projectId)) !== 'terminal') {
    return openDraft(projectId, homeWorkspaceId, navigate)
  }
  return startThread({
    inFlightKey: `thread:home:${homeWorkspaceId}`,
    projectId,
    workspaceId: homeWorkspaceId,
    presentation: 'terminal',
    onCreated: (chatId) => openHomeChat(projectId, homeWorkspaceId, chatId, navigate),
  })
}
