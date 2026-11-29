import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'
import { report, UNREACHED } from '@/lib/errors/report'
import {
  draftLanding,
  draftOfPane,
  finishDraftThread,
  keepDraftView,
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
  const holdsWork = Boolean(prompt.text || prompt.files?.length)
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
  })
    .catch((err: unknown) => {
      if (!created) throw err
      report(err, { action: 'Could not send that prompt', fallback: UNREACHED })
    })
    .finally(() => {
      useDraftSendingStore.setState({ [draft.draftId]: false })
      const lost = !created && holdsWork
      if (lost) keepDraftView(draft)
    })
  return created
}
