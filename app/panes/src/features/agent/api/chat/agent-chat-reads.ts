import { slashCatalogForWorkspace } from '@/lib/workspace/capability-url'
import { apiFetch, apiFetchRaw } from '@/lib/api/fetch'
import { isMissingRouteError, isNotFoundError } from '@/lib/errors/problem/api-error'
import type { PromptOutcome } from '@/features/agent/api/prompt/prompt-outcome'
import { chatBaseOn, threadsBaseForWorkspace } from '@/lib/workspace/capability-url'
import type { SlashCatalog } from '@/features/agent/api/slash-catalog'

export function chatBase(wsId: string): string {
  return threadsBaseForWorkspace(wsId)
}

export async function readPromptOutcomes(
  wsId: string,
  chatId: string,
  requestIds: string[],
): Promise<Record<string, PromptOutcome> | null> {
  const query = new URLSearchParams(requestIds.map((requestId) => ['requestId', requestId]))
  const path = `${chatBase(wsId)}/${encodeURIComponent(chatId)}/prompt-outcomes?${query}`
  try {
    return await apiFetch<Record<string, PromptOutcome>>(path)
  } catch (err) {
    if (isMissingRouteError(err)) return null
    throw err
  }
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
