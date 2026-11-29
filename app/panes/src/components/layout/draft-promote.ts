import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'
import {
  draftLanding,
  draftOfPane,
  finishDraftThread,
  useDraftSendingStore,
  type DraftPrompt,
} from './draft-thread'
import { startThread } from './thread-create'

export async function promoteDraftThread(
  paneId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<boolean> {
  const draft = draftOfPane(paneId)
  if (!draft || useDraftSendingStore.getState()[draft.draftId]) return false
  useDraftSendingStore.setState({ [draft.draftId]: true })
  const home = getHomeWorkspaceId(draft.projectId) === draft.workspaceId
  let created = false
  await startThread({
    inFlightKey: `draft:${draft.draftId}`,
    projectId: draft.projectId,
    workspaceId: draft.workspaceId,
    parentId: home ? '' : draft.parentId || draft.workspaceId,
    ...draftLanding(prompt),
    onCreated: (chatId) => {
      created = true
      return finishDraftThread(draft, chatId, prompt, typedSince)
    },
  }).finally(() => useDraftSendingStore.setState({ [draft.draftId]: false }))
  return created
}
