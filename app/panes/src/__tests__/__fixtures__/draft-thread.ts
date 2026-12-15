import { afterEach } from 'vitest'
import { handleCreate } from '@/components/layout/create-actions'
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
  parentId: string,
  navigate: Parameters<typeof handleCreate>[2],
  presentation: 'chat' | 'terminal' = 'chat',
): Promise<void> {
  await handleCreate(parentId, 'thread', navigate, presentation)
}
