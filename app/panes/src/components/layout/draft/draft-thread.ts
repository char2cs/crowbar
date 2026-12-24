import { create } from 'zustand'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import { setChatPermissionLevel } from '@/features/agent/api/chat/agent-chat-commands'
import { report, UNREACHED } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { holdDraftFiles, type DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { forgetDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload-draft-files'
import {
  dropCarriedPrompt,
  recordCarriedPrompt,
  sendPrompt,
} from '@/features/agent/stores/outbox/chat-outbox'
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
import type { DraftPrompt } from './draft-prompt'
import type { DraftSpec } from './draft-spec'

type FirstMessage = Omit<DraftPrompt, 'permissionLevel' | 'files' | 'placement'>

export function draftOfPane(paneId: string): DraftSpec | null {
  const pane = windowPaneStore.getState().panes[paneId]
  if (!pane?.chatId || !pane.draft?.spaceId) return null
  return { ...pane.draft, paneId, draftId: pane.chatId }
}

export function draftLanding(prompt: DraftPrompt): {
  presentation: LandingChatPresentation
  providerId: string
} {
  return { presentation: prompt.presentation ?? 'chat', providerId: prompt.provider }
}

export const useDraftSendingStore = create<Record<string, boolean | undefined>>()(() => ({}))

interface SentThread {
  text: string
  presentation: LandingChatPresentation
  placement?: ChatPlacement
}

export function showSentThread(draft: DraftSpec, chatId: string, sent: SentThread): void {
  if (sent.text) recordCarriedPrompt(chatId, sent.text)
  presetChatLandingPresentation(chatId, sent.presentation)
  windowPaneStore.getState().paneActions.retargetPane(draft.paneId, chatId, null, sent.placement)
}

export function takeBackSentThread(draft: DraftSpec, chatId: string): void {
  const { paneId, draftId, ...target } = draft
  dropCarriedPrompt(chatId)
  const typed = readDraft(chatId)
  if (typed) writeDraft(draftId, paragraphs([readDraft(draftId), typed]))
  const { panes, paneActions } = windowPaneStore.getState()
  if (panes[paneId]?.chatId !== chatId) return
  paneActions.retargetPane(paneId, draftId, null)
  paneActions.holdDraftTarget(draftId, target)
}

export async function finishDraftThread(
  draft: DraftSpec,
  chatId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  useDraftSendingStore.setState({ [chatId]: true })
  await handOverPrompt(chatId, prompt, typedSince).finally(() => leaveDraft(draft, chatId))
}

function leaveDraft({ draftId }: DraftSpec, chatId: string): void {
  useDraftSendingStore.setState({ [chatId]: false })
  holdDraftFiles(draftId, [])
  forgetDraftPick(draftId)
  forgetFooterValues(draftId)
}

async function handOverPrompt(
  chatId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  const { permissionLevel, files = [], placement: _, ...message } = prompt
  const before = readDraft(chatId)
  if (message.text) writeDraft(chatId, paragraphs([message.text, before]))
  const links = await uploadOrReport(chatId, files)
  if (permissionLevel) await writeLevel(chatId, permissionLevel)
  if (message.text) dropCarriedPrompt(chatId)
  const unsent = sendOrKeep(chatId, message, links)
  const typed = typedSince()
  const parts = prompt.presentation === 'terminal' ? [typed, ...unsent] : [...unsent, typed]
  writeDraft(chatId, paragraphs([...parts, before]))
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
