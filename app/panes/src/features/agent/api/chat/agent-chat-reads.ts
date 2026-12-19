import { apiFetch, apiFetchRaw } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/api/agent-chat-reads.ts
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { chatBaseOn, threadsBaseForWorkspace } from '@/lib/workspace/scope/workspace-scope-url'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentChatFolder } from '@/features/agent/api/folder/agent-chat-folder'
import type { AgentChatFolderWire } from '@/features/agent/api/folder/agent-chat-folder-wire'
import type { FolderShift } from '@/features/agent/api/folder/folder-shift'
import type { SlashCatalog } from '@/features/agent/api/slash/slash-catalog'
=======
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { chatBaseOn, threadsBaseForWorkspace } from '@/lib/workspace/scope/workspace-scope-url'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentChatFolder } from '@/features/agent/api/folder/agent-chat-folder'
import type { AgentChatFolderWire } from '@/features/agent/api/folder/agent-chat-folder-wire'
import type { FolderShift } from '@/features/agent/api/folder/folder-shift'
import type { SlashCatalog } from '@/features/agent/api/slash/slash-catalog'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/chat/agent-chat-reads.ts

export function chatBase(wsId: string): string {
  return threadsBaseForWorkspace(wsId)
}

export const TERMINAL_WAIT_TRUST = 'workspace_trust'

export function mapChat(c: AgentChat): AgentChat {
  return {
    id: c.id,
    workspaceId: c.workspaceId,
    title: c.title,
    liveRunnerId: c.liveRunnerId,
    terminalSessionId: c.terminalSessionId,
    surface: c.surface,
    activeProviderId: c.activeProviderId,
    working: c.working,
    createdAt: c.createdAt,
    version: c.version,
    phase: c.phase,
    parentId: c.parentId ?? '',
    order: c.order ?? 0,
    model: c.model ?? '',
    effort: c.effort ?? '',
    launchModel: c.launchModel ?? '',
    launchEffort: c.launchEffort ?? '',
    permissionLevel: c.permissionLevel,
    terminalWait: c.terminalWait
      ? { kind: c.terminalWait.kind ?? '', answers: c.terminalWait.answers }
      : undefined,
    pendingMove: c.pendingMove,
  }
}

function mapFolder(f: AgentChatFolderWire): AgentChatFolder {
  return {
    id: f.id,
    workspaceId: f.workspaceId,
    parentId: f.parentId ?? '',
    name: f.title,
    order: f.order ?? 0,
  }
}

export function mapShift(raw: Partial<FolderShift> | null): AgentChatFolder[] {
  return (raw?.shifted ?? []).map(mapFolder)
}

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
