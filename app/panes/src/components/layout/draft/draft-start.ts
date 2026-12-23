import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { hostIdForProject } from '@/lib/host/host-resolve'
import { report, UNREACHED } from '@/lib/errors/report'
import { putLocalOperation } from '@/core/entities/operation/list/operations'
import type { Operation } from '@/core/entities/operation/operation'
import { forgetLocalOperation } from '@/lib/store/local-operations'
import { createSurfaceFor } from '@/features/agent/api/provider/agent-providers-api'
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { DraftSpec } from './draft-spec'
import { enabledProvider, readUnreadHostProviders } from '../action/thread-create'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'

interface FooterSubmit {
  ext: string
  submit: string
  values: Record<string, FieldValue>
}

interface DraftStart {
  draft: DraftSpec
  providerId: string
  presentation: LandingChatPresentation
  prompt: string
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
  { draft, prompt, footers }: DraftStart,
  thread: { id: string; provider: string; surface?: LandingChatPresentation },
): string {
  return JSON.stringify({
    ...thread,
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

export async function startDraftThread(start: DraftStart): Promise<void> {
  const provider = await chosenProvider(start.draft.spaceId, start.providerId)
  if (!provider) return
  const surface = createSurfaceFor(provider, start.presentation)
  const id = crypto.randomUUID()
  const local = creating(start, id)
  putLocalOperation(local)
  try {
    await post(start, { id, provider: provider.id, surface })
  } catch (err) {
    forgetLocalOperation(id)
    report(err, { action: COULD_NOT_START, fallback: UNREACHED })
    return
  }
  putLocalOperation({ ...local, state: 'succeeded' })
  if (surface) presetChatLandingPresentation(id, surface)
  await start.onCreated(id)
}
