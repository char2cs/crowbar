import { create } from 'zustand'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { setChatPermissionLevel } from '@/features/agent/api/chat/agent-chat-commands'
import { report, UNREACHED } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
<<<<<<< HEAD:app/panes/src/components/layout/draft/draft-thread.ts
import { holdDraftFiles, type DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { forgetDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload/upload-draft-files'
import { sendPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import { chatSession } from '@/entries/chat-pane/chat-session'
=======
import { holdDraftFiles, type DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { forgetDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload/upload-draft-files'
import { sendPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import { chatSession } from '@/entries/chat-pane/chat-session'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/components/layout/draft-thread.ts
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import type { DraftPrompt } from './draft-prompt'
import type { DraftSpec } from './draft-spec'

type FirstMessage = Omit<DraftPrompt, 'permissionLevel' | 'files'>

export function draftOfPane(paneId: string): DraftSpec | null {
  const draftId = windowPaneStore.getState().panes[paneId]?.chatId
  const { draft } = chatSession.getState()
  if (!draftId || !draft.spaceId) return null
  return { ...draft, paneId, draftId }
}

export function draftLanding(prompt: DraftPrompt): {
  presentation: LandingChatPresentation
  providerId: string
} {
  return { presentation: prompt.presentation ?? 'chat', providerId: prompt.provider }
}

export const useDraftSendingStore = create<Record<string, boolean | undefined>>()(() => ({}))

export async function finishDraftThread(
  draft: DraftSpec,
  chatId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  useDraftSendingStore.setState({ [chatId]: true })
  await handOverPrompt(draft, chatId, prompt, typedSince).finally(() => leaveDraft(draft, chatId))
}

function leaveDraft(draft: DraftSpec, chatId: string): void {
  useDraftSendingStore.setState({ [chatId]: false })
  holdDraftFiles(draft.draftId, [])
  forgetDraftPick(draft.draftId)
  forgetFooterValues(draft.draftId)
  if (stillShows(draft)) {
    windowPaneStore.getState().paneActions.retargetPane(draft.paneId, chatId, null)
  }
}

async function handOverPrompt(
  draft: DraftSpec,
  chatId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  const { permissionLevel, files = [], ...message } = prompt
  const before = readDraft(chatId)
  if (message.text) writeDraft(chatId, paragraphs([message.text, before]))
  const links = await uploadOrReport(chatId, files)
  if (permissionLevel) await writeLevel(chatId, permissionLevel)
  const unsent = sendOrKeep(chatId, message, links)
  const typed = stillShows(draft) ? typedSince() : ''
  const parts = prompt.presentation === 'terminal' ? [typed, ...unsent] : [...unsent, typed]
  writeDraft(chatId, paragraphs([...parts, before]))
}

function stillShows({ paneId, draftId }: DraftSpec): boolean {
  return windowPaneStore.getState().panes[paneId]?.chatId === draftId
}

function paragraphs(parts: string[]): string {
  return parts.filter(Boolean).join('\n\n')
}

function uploadOrReport(chatId: string, files: DraftFile[]): Promise<string[] | null> {
  return uploadDraftFiles(chatId, chatId, files).catch((err: unknown) => {
    report(err, { action: 'Could not attach that file', fallback: UNREACHED })
    return null
  })
}

function writeLevel(chatId: string, level: PermissionLevel): Promise<unknown> {
  return setChatPermissionLevel(chatId, chatId, level).catch((err: unknown) =>
    report(err, { action: 'Could not set permission level', fallback: UNREACHED }),
  )
}

function sendOrKeep(
  chatId: string,
  { presentation, ...message }: FirstMessage,
  links: string[] | null,
): string[] {
  if (links === null) return [message.text]
  if (!message.text && links.length === 0) return []
  if (presentation === 'terminal') return links
  const text = [message.text, ...links].join('\n\n')
  const sent = sendPrompt(chatId, chatId, { ...message, text, acceptsDuring: [] })
  if (sent.ok) return []
  const refused = new UserFacingError(sent.error ?? 'This prompt could not be sent.')
  report(refused, { action: 'Could not send that prompt' })
  return [text]
}
