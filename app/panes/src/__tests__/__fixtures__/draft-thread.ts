import { afterEach } from 'vitest'
import {
  navigateThenOpenChat,
  openChatInOwnView,
  type NavigateFn,
} from '@/components/layout/open-actions'
import { startThread } from '@/components/layout/thread-create'
import type { DraftPrompt } from '@/components/layout/draft-prompt'
import { isDraftChatId } from '@/features/agent/lib/draft-chat'
import { forgetOutbox } from '@/features/agent/stores/chat-outbox'
import { chatStore } from '@/features/agent/stores/chat-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

export const FIRST_PROMPT: DraftPrompt = { text: 'hello', provider: '', model: '', effort: '' }

afterEach(() => {
  for (const chatId of Object.keys(chatStore.getState().outbox)) forgetOutbox(chatId)
})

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
    onCreated: (chatId) => {
      if (!openChatInOwnView(chatId, workspaceId)) {
        void navigateThenOpenChat(navigate, { projectId, repoId: 'r1', wsId: workspaceId }, chatId)
      }
    },
  })
}
