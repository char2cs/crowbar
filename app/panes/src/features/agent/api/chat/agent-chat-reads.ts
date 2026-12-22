import { apiFetch, apiFetchRaw } from '@/lib/api/fetch'
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { chatBaseOn, threadsBaseForWorkspace } from '@/lib/workspace/capability-url'
import type { SlashCatalog } from '@/features/agent/api/slash/slash-catalog'

export function chatBase(wsId: string): string {
  return threadsBaseForWorkspace(wsId)
}

export const TERMINAL_WAIT_TRUST = 'workspace_trust'

export async function readBlob(
  hostId: string,
  chatId: string,
  ref: string,
  signal?: AbortSignal,
): Promise<string | null> {
  const url = `${chatBaseOn(hostId, chatId)}/blobs/${encodeURIComponent(ref)}`
  try {
    return await (await apiFetchRaw(url, { signal })).text()
  } catch (err: unknown) {
    if (isNotFoundError(err)) return null
    throw err
  }
}

export async function getSlashCatalog(
  wsId: string,
  id: string,
  signal?: AbortSignal,
): Promise<SlashCatalog> {
  const raw = await apiFetch<SlashCatalog>(
    `${chatBase(wsId)}/${encodeURIComponent(id)}/slash-catalog`,
    { signal },
    { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 },
  )
  return { ...raw, items: raw?.items ?? [], warnings: raw?.warnings ?? [] }
}
