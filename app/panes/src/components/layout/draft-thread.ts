import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'
import { setChatPermissionLevel } from '@/features/agent/api/agent-chat-commands'
import { report, UNREACHED } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { holdDraftFiles } from '@/features/agent/composer/lib/draft-files'
import { forgetDraftPick } from '@/features/agent/composer/lib/draft-pick'
import { readDraft, writeDraft } from '@/features/agent/composer/lib/draft-persistence'
import { uploadDraftFiles } from '@/features/agent/composer/lib/upload-draft-files'
import { sendPrompt } from '@/features/agent/stores/chat-outbox'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { LandingChatPresentation } from '@/features/settings/lib/chat-presentation'

export interface DraftSpec {
  paneId: string
  draftId: string
  projectId: string
  workspaceId: string
  parentId: string
}

export interface DraftPrompt {
  text: string
  provider: string
  model: string
  effort: string
  permissionLevel?: PermissionLevel | ''
  presentation?: LandingChatPresentation
  files?: File[]
}

type FirstMessage = Omit<DraftPrompt, 'permissionLevel' | 'files'>

export function draftOfPane(paneId: string): DraftSpec | null {
  const { panes, views } = windowPaneStore.getState()
  const pane = panes[paneId]
  if (!pane?.chatId || !pane.workspaceId || !pane.viewId) return null
  const projectId = views[pane.viewId]?.projectId
  if (!projectId) return null
  return {
    paneId,
    draftId: pane.chatId,
    projectId,
    workspaceId: pane.workspaceId,
    parentId: pane.draftParentId ?? '',
  }
}

export function draftLanding(prompt: DraftPrompt): {
  presentation: LandingChatPresentation
  providerId: string
} {
  return { presentation: prompt.presentation ?? 'chat', providerId: prompt.provider }
}

export async function finishDraftThread(
  draft: DraftSpec,
  chatId: string,
  prompt: DraftPrompt,
  typedSince: () => string,
): Promise<void> {
  const { permissionLevel, files = [], ...message } = prompt
  if (message.text) writeDraft(chatId, message.text)
  const links = await uploadOrReport(draft.workspaceId, chatId, files)
  if (permissionLevel) await writeLevel(draft.workspaceId, chatId, permissionLevel)
  const unsent = sendOrKeep(draft.workspaceId, chatId, message, links)
  const { panes, paneActions } = windowPaneStore.getState()
  const held = panes[draft.paneId]?.chatId === draft.draftId
  const typed = held ? typedSince() : ''
  const parts = prompt.presentation === 'terminal' ? [typed, ...unsent] : [...unsent, typed]
  settleDraft(chatId, message.text, parts)
  holdDraftFiles(draft.draftId, [])
  forgetDraftPick(draft.draftId)
  if (held) paneActions.retargetPane(draft.paneId, chatId, null)
}

function settleDraft(chatId: string, held: string, parts: string[]): void {
  const box = readDraft(chatId)
  const gained = box.startsWith(held) ? box.slice(held.length).trim() : box
  const next = [...parts, gained].filter(Boolean).join('\n\n')
  if (next !== box) writeDraft(chatId, next)
}

function uploadOrReport(wsId: string, chatId: string, files: File[]): Promise<string[] | null> {
  return uploadDraftFiles(wsId, chatId, files).catch((err: unknown) => {
    report(err, { action: 'Could not attach that file', fallback: UNREACHED })
    return null
  })
}

function writeLevel(wsId: string, chatId: string, level: PermissionLevel): Promise<unknown> {
  return setChatPermissionLevel(wsId, chatId, level).catch((err: unknown) =>
    report(err, { action: 'Could not set permission level', fallback: UNREACHED }),
  )
}

function sendOrKeep(
  wsId: string,
  chatId: string,
  { presentation, ...message }: FirstMessage,
  links: string[] | null,
): string[] {
  if (links === null) return [message.text]
  if (presentation === 'terminal') return links
  const text = [message.text, ...links].join('\n\n')
  const sent = sendPrompt(wsId, chatId, { ...message, text, steer: false })
  if (sent.ok) return []
  const refused = new UserFacingError(sent.error ?? 'This prompt could not be sent.')
  report(refused, { action: 'Could not send that prompt' })
  return [text]
}
