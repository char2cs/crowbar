import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import type { LandingChatPresentation } from '@/features/settings/lib/chat-presentation'
import { apiFetch } from '@/lib/api/fetch'
import { operationHeaders } from '@/core/entities/run-operation'
import { chatBase } from '@/features/agent/api/agent-chat-reads'

export async function createChat(
  id: string,
  opId: string,
  wsId: string,
  provider: string,
  parentId = '',
  surface?: LandingChatPresentation,
): Promise<string> {
  const body = JSON.stringify({
    id,
    provider,
    parentId,
    workspaceId: wsId,
    ...(surface && { surface }),
  })
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}`, {
    method: 'POST',
    headers: { ...JSON_HEADERS, ...operationHeaders(opId) },
    body,
  })
  return res.id
}
