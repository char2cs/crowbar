import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { hostIdForProject } from '@/lib/host/host-resolve'
import { hostFailureKind } from '@/lib/api/errors'
import { ApiError } from '@/lib/errors/problem/api-error'
import { report, UNREACHED } from '@/lib/errors/report'
import { putLocalOperation } from '@/core/entities/operation/list/operations'
import type { Operation } from '@/core/entities/operation/operation'
import { forgetLocalOperation } from '@/lib/store/local-operations'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { DraftPrompt } from './draft-prompt'
import type { DraftSpec } from './draft-spec'
import { acceptDraft, showSentThread, takeBackSentThread } from './draft-thread'
import {
  attemptDraft,
  forgetDraftAttempt,
} from '@/features/agent/composer/draft/persist/draft-attempt'
import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { heldFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { enabledProvider, readUnreadHostProviders } from '../action/thread-create'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'

interface FooterSubmit {
  ext: string
  submit: string
  values: Record<string, FieldValue>
}

type DraftChoice = Pick<DraftPrompt, 'model' | 'effort' | 'permissionLevel'>

interface DraftStart {
  choice: DraftChoice
  draft: DraftSpec
  providerId: string
  presentation: LandingChatPresentation
  prompt: string
  sent: string
  placement?: ChatPlacement
  footers: FooterSubmit[]
  onCreated: (chatId: string) => Promise<void>
}

const COULD_NOT_START = 'Could not start that thread'

async function chosenProvider(spaceId: string, preferred: string) {
  const read = readUnreadHostProviders(spaceId)
  if (read && !(await read)) return null
  return enabledProvider(spaceId, preferred)
}

function bodyOf(
  { draft, prompt, footers, choice }: DraftStart,
  thread?: { id: string; provider: string; surface?: LandingChatPresentation },
): string {
  return JSON.stringify({
    ...thread,
    ...choice,
    folder: draft.folderId,
    parentThreadId: draft.parentThreadId,
    prompt,
    footers,
  })
}

function post(
  start: DraftStart,
  thread: { id: string; provider: string; surface?: LandingChatPresentation },
): Promise<unknown> {
  const space = encodeURIComponent(start.draft.spaceId)
  const path = qualify(hostIdForProject(start.draft.spaceId), `/v1/spaces/${space}/threads`)
  const headers = { 'Content-Type': 'application/json', 'Idempotency-Key': thread.id }
  return apiFetch(path, { method: 'POST', headers, body: bodyOf(start, thread) })
}

function creating({ draft }: DraftStart, id: string): Operation {
  const now = new Date().toISOString()
  return {
    id,
    kind: 'thread.create',
    label: 'New thread',
    spaceId: draft.spaceId,
    threadId: id,
    folderId: draft.folderId,
    parentThreadId: draft.parentThreadId,
    state: 'accepted',
    items: [],
    dismissed: false,
    version: 0,
    createdAt: now,
    updatedAt: now,
    local: true,
  }
}

function takeBack({ draft }: DraftStart, id: string): void {
  forgetLocalOperation(id)
  takeBackSentThread(draft, id)
}

function wasAnswered(err: unknown): boolean {
  return err instanceof ApiError && hostFailureKind(err) !== 'unreachable'
}

async function posted(start: DraftStart, id: string): Promise<boolean> {
  try {
    const provider = await chosenProvider(start.draft.spaceId, start.providerId)
    if (provider) await post(start, { id, provider: provider.id, surface: start.presentation })
    return !!provider
  } catch (err) {
    if (wasAnswered(err)) forgetDraftAttempt(start.draft.draftId)
    report(err, { action: COULD_NOT_START, fallback: UNREACHED })
    return false
  }
}

function chosenIn({ draft, prompt, providerId, choice }: DraftStart, pressed: string): string {
  const { draftId, folderId, parentThreadId } = draft
  const words = [pressed, prompt]
  const place = [folderId, parentThreadId]
  return JSON.stringify([words, place, providerId, choice, heldFooterValues(draftId)])
}

export async function startDraftThread(start: DraftStart): Promise<void> {
  const { draftId } = start.draft
  const pressed = readDraft(draftId)
  const id = attemptDraft(draftId, chosenIn(start, pressed))
  const local = creating(start, id)
  putLocalOperation(local)
  const { sent, presentation, placement } = start
  const show = () => showSentThread(start.draft, id, { text: sent, presentation, placement })
  const opensWindow = placement === 'pip'
  if (!opensWindow) show()
  if (!(await posted(start, id))) return takeBack(start, id)
  forgetDraftAttempt(draftId)
  acceptDraft(start.draft, id, pressed, presentation)
  if (opensWindow) show()
  putLocalOperation({ ...local, state: 'succeeded' })
  await start.onCreated(id)
}
