import { footerEntries } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { report, UNREACHED } from '@/lib/errors/report'
import type { DraftPrompt } from './draft-prompt'
import type { DraftSpec } from './draft-spec'
import { startDraftThread } from './draft-start'
import { draftLanding, draftOfPane, finishDraftThread, useDraftSendingStore } from './draft-thread'

const NOT_SENT = 'Could not send that prompt'

interface Outcome {
  created: boolean
}

function carriesText(prompt: DraftPrompt): boolean {
  return prompt.presentation !== 'terminal' && !prompt.files?.length
}

function agentChoice({ model, effort, permissionLevel }: DraftPrompt) {
  return { model, effort, permissionLevel }
}

function startSending(draft: DraftSpec): void {
  useDraftSendingStore.setState({ [draft.draftId]: true })
}

function stopSending(draft: DraftSpec): void {
  useDraftSendingStore.setState({ [draft.draftId]: false })
}

function reportAfterCreate(outcome: Outcome, err: unknown): void {
  if (!outcome.created) throw err
  report(err, { action: NOT_SENT, fallback: UNREACHED })
}

function handOver(
  outcome: Outcome,
  draft: DraftSpec,
  prompt: DraftPrompt,
  typedSince: () => string,
) {
  return (chatId: string): Promise<void> => {
    outcome.created = true
    return finishDraftThread(draft, chatId, prompt, typedSince)
  }
}

export async function promoteDraftThread(
  paneId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<boolean> {
  const draft = draftOfPane(paneId)
  if (!draft || useDraftSendingStore.getState()[draft.draftId]) return false
  startSending(draft)
  const carried = carriesText(prompt)
  const handed = carried ? { ...prompt, text: '' } : prompt
  const outcome: Outcome = { created: false }
  await startDraftThread({
    draft,
    ...draftLanding(prompt),
    choice: agentChoice(prompt),
    prompt: carried ? prompt.text : '',
    sent: prompt.presentation === 'terminal' ? '' : prompt.text,
    placement: prompt.placement,
    footers: footerEntries(draft.draftId),
    onCreated: handOver(outcome, draft, handed, typedSince),
  })
    .catch((err: unknown) => reportAfterCreate(outcome, err))
    .finally(() => stopSending(draft))
  return outcome.created
}
