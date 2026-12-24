import { openHomeChat } from './open-actions'
import { draftModeOf, type DraftTarget } from '@/entries/document/draft-target'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import type { NavigateFn } from './navigate-fn'
import { useDraftSendingStore } from '@/components/layout/draft/draft-thread'
import { newDraftChatId, placedDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { releaseAutoOpen } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { IS_MOBILE } from '@/lib/shell/platform'
import { startThread, startingProvider } from './thread-create'

function draftIdFor(target: DraftTarget): string {
  const placed = placedDraftChatId(target)
  const shown = Object.values(windowPaneStore.getState().panes).some(
    (pane) => pane.chatId === placed,
  )
  const sending = useDraftSendingStore.getState()[placed]
  return shown || sending ? newDraftChatId() : placed
}

async function openDraft(
  target: DraftTarget,
  homeWorkspaceId: string,
  navigate: NavigateFn,
): Promise<void> {
  const draftId = draftIdFor(target)
  releaseAutoOpen(draftId)
  await openHomeChat(target.spaceId, homeWorkspaceId, draftId, navigate)
  windowPaneStore.getState().paneActions.holdDraftTarget(draftId, target)
}

export function openDraftThread(target: DraftTarget, navigate: NavigateFn): Promise<void> {
  return openDraft(target, target.spaceId, navigate)
}

export function declaredDraft(
  at: Omit<DraftTarget, 'mode'>,
  declared: string | undefined,
  failed: string,
): DraftTarget | null {
  const mode = draftModeOf(declared)
  if (mode) return { ...at, mode }
  const reason = `the new-thread mode "${declared ?? ''}" is not known`
  report(new UserFacingError(reason), { action: failed })
  return null
}

export function handleCreateHomeThread(
  projectId: string,
  homeWorkspaceId: string,
  navigate: NavigateFn,
): Promise<void> {
  if (IS_MOBILE || createSurfaceFor(startingProvider(projectId)) !== 'terminal') {
    const target = { spaceId: projectId, folderId: '', parentThreadId: '' }
    return openDraft({ ...target, mode: 'new' }, homeWorkspaceId, navigate)
  }
  return startThread({
    inFlightKey: `thread:home:${homeWorkspaceId}`,
    projectId,
    workspaceId: homeWorkspaceId,
    presentation: 'terminal',
    onCreated: (chatId) => openHomeChat(projectId, homeWorkspaceId, chatId, navigate),
  })
}
