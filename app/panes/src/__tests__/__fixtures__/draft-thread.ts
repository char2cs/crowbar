import { afterEach } from 'vitest'
import { handleCreate } from '@/components/layout/create-actions'
import { handleCreateHomeThread } from '@/components/layout/home-actions'
import type { DraftPrompt } from '@/components/layout/draft-prompt'
import {
  draftLanding,
  finishDraftThread,
  useDraftSendingStore,
} from '@/components/layout/draft-thread'
import { startThread } from '@/components/layout/thread-create'
import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'
import { isDraftChatId } from '@/features/agent/lib/draft-chat'
import { forgetOutbox } from '@/features/agent/stores/chat-outbox'
import { chatStore } from '@/features/agent/stores/chat-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

export const FIRST_PROMPT: DraftPrompt = { text: 'hello', provider: '', model: '', effort: '' }

afterEach(() => {
  for (const chatId of Object.keys(chatStore.getState().outbox)) forgetOutbox(chatId)
})

export async function promoteDraftThread(
  paneId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<boolean> {
  const { panes, views } = windowPaneStore.getState()
  const pane = panes[paneId]
  const projectId = views[pane?.viewId ?? '']?.projectId
  if (!pane?.chatId || !pane.workspaceId || !projectId) return false
  if (useDraftSendingStore.getState()[pane.chatId]) return false
  const draft = {
    paneId,
    draftId: pane.chatId,
    spaceId: projectId,
    folderId: '',
    parentThreadId: '',
    mode: 'new' as const,
  }
  const wsId = pane.workspaceId
  const home = getHomeWorkspaceId(projectId) === wsId
  const { adoptBackgroundChat, tagDraftThread } = windowPaneStore.getState().paneActions
  useDraftSendingStore.setState({ [draft.draftId]: true })
  let created = false
  await startThread({
    inFlightKey: `draft:${draft.draftId}`,
    projectId,
    workspaceId: wsId,
    parentId: home ? '' : pane.draftParentId || wsId,
    ...draftLanding(prompt),
    onCreated: (chatId) => {
      created = true
      return finishDraftThread(draft, chatId, prompt, typedSince)
    },
  })
    .catch((err: unknown) => {
      if (!created) throw err
    })
    .finally(() => {
      useDraftSendingStore.setState({ [draft.draftId]: false })
      if (created || !(prompt.text || prompt.files?.length)) return
      adoptBackgroundChat(draft.draftId, projectId, wsId)
      tagDraftThread(draft.draftId, pane.draftParentId ?? '')
    })
  return created
}

export function draftPaneId(): string | undefined {
  return Object.values(windowPaneStore.getState().panes).find((p) => isDraftChatId(p.chatId))?.id
}

export async function createThread(
  parentId: string,
  ...rest: [navigate: Parameters<typeof handleCreate>[2], presentation?: 'chat' | 'terminal']
): Promise<void> {
  await handleCreate(parentId, 'thread', ...rest)
  const paneId = draftPaneId()
  if (paneId) await promoteDraftThread(paneId, FIRST_PROMPT, () => '')
}

export async function createHomeThread(
  projectId: string,
  homeWorkspaceId: string,
  navigate: Parameters<typeof handleCreateHomeThread>[2],
): Promise<void> {
  windowPaneStore.setState({ activeProjectId: projectId })
  await handleCreateHomeThread(projectId, homeWorkspaceId, navigate)
  const paneId = draftPaneId()
  if (paneId) await promoteDraftThread(paneId, FIRST_PROMPT, () => '')
}
