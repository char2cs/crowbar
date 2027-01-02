import { slashCatalogForWorkspace } from '@/lib/workspace/capability-url'
import { apiFetch, apiFetchRaw } from '@/lib/api/fetch'
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { chatBaseOn, threadsBaseForWorkspace } from '@/lib/workspace/capability-url'
import type { SlashCatalog } from '@/features/agent/api/slash-catalog'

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

async function slashCatalogAt(url: string, signal?: AbortSignal): Promise<SlashCatalog> {
  const once = { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 }
  const raw = await apiFetch<SlashCatalog>(url, { signal }, once)
  return { ...raw, items: raw?.items ?? [], warnings: raw?.warnings ?? [] }
}

export async function getSlashCatalog(
  wsId: string,
  id: string,
  signal?: AbortSignal,
): Promise<SlashCatalog> {
  return slashCatalogAt(`${chatBase(wsId)}/${encodeURIComponent(id)}/slash-catalog`, signal)
}

export async function getPlaceSlashCatalog(
  placeId: string,
  providerId: string,
  signal?: AbortSignal,
): Promise<SlashCatalog> {
  const query = `?provider=${encodeURIComponent(providerId)}`
  return slashCatalogAt(`${slashCatalogForWorkspace(placeId)}${query}`, signal)
}
