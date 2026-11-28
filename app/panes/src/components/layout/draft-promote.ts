import { create } from 'zustand'
import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'
import { draftLanding, draftOfPane, finishDraftThread, type DraftPrompt } from './draft-thread'
import { startThread } from './thread-create'

export const useDraftSendingStore = create<Record<string, boolean | undefined>>()(() => ({}))

export function promoteDraftThread(
  paneId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  const draft = draftOfPane(paneId)
  if (!draft || useDraftSendingStore.getState()[draft.draftId]) return Promise.resolve()
  useDraftSendingStore.setState({ [draft.draftId]: true })
  const home = getHomeWorkspaceId(draft.projectId) === draft.workspaceId
  return startThread({
    inFlightKey: `draft:${draft.draftId}`,
    projectId: draft.projectId,
    workspaceId: draft.workspaceId,
    parentId: home ? '' : draft.parentId || draft.workspaceId,
    ...draftLanding(prompt),
    onCreated: (chatId) => finishDraftThread(draft, chatId, prompt, typedSince),
  }).finally(() => useDraftSendingStore.setState({ [draft.draftId]: false }))
}
