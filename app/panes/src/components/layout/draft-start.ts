import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host-path'
import { hostIdForProject } from '@/lib/host-resolve'
import { report, UNREACHED } from '@/lib/errors/report'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import { createSurfaceFor } from '@/features/agent/api/agent-providers-api'
import { presetChatLandingPresentation } from '@/features/agent/hooks/use-chat-presentation'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/field-value'
import type { DraftSpec } from './draft-spec'
import { draftScope } from './draft-thread'
import { enabledProvider, readUnreadHostProviders } from './thread-create'
import type { LandingChatPresentation } from '@/features/settings/lib/chat-presentation'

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

export async function startDraftThread(start: DraftStart): Promise<void> {
  const provider = await chosenProvider(start.draft.spaceId, start.providerId)
  if (!provider) return
  const surface = createSurfaceFor(provider, start.presentation)
  const id = crypto.randomUUID()
  try {
    await post(start, { id, provider: provider.id, surface })
  } catch (err) {
    report(err, { action: COULD_NOT_START, fallback: UNREACHED })
    return
  }
  if (surface) presetChatLandingPresentation(id, surface)
  recordWorkspaceScope({ projectId: start.draft.spaceId, repoId: '', wsId: draftScope(id) })
  await start.onCreated(id)
}
