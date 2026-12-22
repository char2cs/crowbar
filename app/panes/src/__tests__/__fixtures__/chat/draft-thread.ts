import { afterEach } from 'vitest'
import { releaseOutboxHolds } from '@/__tests__/__fixtures__/chat/agent-chat'
import { openHomeChat } from '@/components/layout/action/open-actions'
import type { NavigateFn } from '@/components/layout/action/navigate-fn'
import { startThread } from '@/components/layout/action/thread-create'
import type { DraftPrompt } from '@/components/layout/draft/draft-prompt'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

export const FIRST_PROMPT: DraftPrompt = { text: 'hello', provider: '', model: '', effort: '' }

afterEach(releaseOutboxHolds)

export function draftPaneId(): string | undefined {
  return Object.values(windowPaneStore.getState().panes).find((p) => isDraftChatId(p.chatId))?.id
}

export async function createThread(
  workspaceId: string,
  navigate: NavigateFn,
  presentation: 'chat' | 'terminal' = 'chat',
): Promise<void> {
  const projectId = 'p1'
  await startThread({
    inFlightKey: `thread:${workspaceId}`,
    projectId,
    workspaceId,
    parentId: workspaceId,
    presentation,
    onCreated: (chatId) => openHomeChat(projectId, workspaceId, chatId, navigate),
  })
}
