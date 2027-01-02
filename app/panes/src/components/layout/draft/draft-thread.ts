import { isOffline, report, reportBackground, UNREACHED } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import {
  dropDraftFiles,
  forgetDraftFiles,
  moveDraftFiles,
  openDraftFiles,
  storedDraftFiles,
  whileSendingFiles,
  type DraftFile,
} from '@/features/agent/composer/draft/persist/draft-file'
import { forgetDraftAttempt } from '@/features/agent/composer/draft/persist/draft-attempt'
import { forgetDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload-draft-files'
import {
  dropCarriedPrompt,
  recordCarriedPrompt,
  sendPrompt,
} from '@/features/agent/stores/sending/prompt-sender'
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
import type { DraftPrompt } from './draft-prompt'
import type { DraftSpec } from './draft-spec'

const TERMINAL = 'terminal'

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

interface SentThread {
  text: string
  presentation: LandingChatPresentation
  placement?: ChatPlacement
}

export function acceptDraft(
  { draftId, paneId }: DraftSpec,
  chatId: string,
  pressed: string,
  presentation: LandingChatPresentation,
): void {
  const held = readDraft(draftId)
  const later = held.startsWith(pressed) ? held.slice(pressed.length).trim() : held
  const stillComposing = windowPaneStore.getState().panes[paneId]?.chatId === draftId
  const unsent = presentation === TERMINAL ? pressed : ''
  const carried = paragraphs([unsent, stillComposing ? later : ''])
  writeDraft(draftId, stillComposing ? '' : later)
  if (carried) writeDraft(chatId, paragraphs([carried, readDraft(chatId)]))
  forgetDraftPick(draftId)
  forgetFooterValues(draftId)
  void moveDraftFiles(draftId, chatId)
}

export function forgetDraft(draftId: string): void {
  writeDraft(draftId, '')
  forgetDraftPick(draftId)
  forgetFooterValues(draftId)
  forgetDraftAttempt(draftId)
  void forgetDraftFiles(draftId)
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
  if (typed) writeDraft(draftId, paragraphs([typed, readDraft(draftId)]))
  const { panes, paneActions } = windowPaneStore.getState()
  if (panes[paneId]?.chatId !== chatId) return
  paneActions.retargetPane(paneId, draftId, null)
  paneActions.holdDraftTarget(draftId, target)
}

async function whileLocked(chatId: string, job: () => Promise<void>): Promise<void> {
  useDraftSendingStore.setState({ [chatId]: true })
  const unlock = () => useDraftSendingStore.setState({ [chatId]: false })
  await job().finally(unlock)
}

export function finishDraftThread(chatId: string, prompt: DraftPrompt): Promise<void> {
  const handOver = () => handOverPrompt(chatId, prompt)
  const send = prompt.files?.length ? () => whileSendingFiles(chatId, handOver) : handOver
  return whileLocked(chatId, send)
}

async function finishLeftFiles(chatId: string): Promise<void> {
  await openDraftFiles(chatId)
  const files = await storedDraftFiles(chatId)
  if (!files?.length) return
  await whileLocked(chatId, async () => {
    const links = await uploadOrReport(chatId, files)
    if (!links) return
    writeDraft(chatId, paragraphs([readDraft(chatId), ...links]))
    await dropDraftFiles(chatId, files)
  })
}

export function finishUnsentFiles(chatId: string): Promise<void> {
  return whileSendingFiles(chatId, () => finishLeftFiles(chatId)).catch((err: unknown) =>
    reportBackground(err, { action: 'Could not read the attached files' }),
  )
}

async function handOverPrompt(chatId: string, prompt: DraftPrompt): Promise<void> {
  const { permissionLevel: _level, files = [], placement: _, ...message } = prompt
  const before = readDraft(chatId)
  if (message.text) writeDraft(chatId, paragraphs([message.text, before]))
  const links = await uploadOrReport(chatId, files)
  if (message.text) dropCarriedPrompt(chatId)
  const unsent = sendOrKeep(chatId, message, links)
  const parts = prompt.presentation === TERMINAL ? [before, ...unsent] : [...unsent, before]
  writeDraft(chatId, paragraphs(parts))
  if (links?.length) await dropDraftFiles(chatId, files)
}

function paragraphs(parts: string[]): string {
  return parts.filter(Boolean).join('\n\n')
}

function uploadOrReport(chatId: string, files: DraftFile[]): Promise<string[] | null> {
  return uploadDraftFiles(chatId, chatId, files).catch(async (err: unknown) => {
    if (!isOffline(err)) await dropDraftFiles(chatId, files)
    report(err, { action: 'Could not attach that file', fallback: UNREACHED })
    return null
  })
}

function sendOrKeep(
  chatId: string,
  { presentation, ...message }: FirstMessage,
  links: string[] | null,
): string[] {
  if (links === null) return [message.text]
  if (!message.text && links.length === 0) return []
  if (presentation === TERMINAL) return links
  const text = [message.text, ...links].join('\n\n')
  const sent = sendPrompt(chatId, chatId, { ...message, text })
  if (sent.ok) return []
  const refused = new UserFacingError(sent.error ?? 'This prompt could not be sent.')
  report(refused, { action: 'Could not send that prompt' })
  return [text]
}
