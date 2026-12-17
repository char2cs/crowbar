import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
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
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...operationHeaders(opId) },
    body: JSON.stringify({
      id,
      provider,
      parentId,
      workspaceId: wsId,
      ...(surface && { surface }),
    }),
  })
  return res.id
}
