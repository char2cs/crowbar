import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import type { CreateChatOptions } from '@/features/agent/api/chat/create-chat-options'
import { apiFetch } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/api/agent-chat-creates.ts
import { operationHeaders } from '@/core/entities/operation/run-operation'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
=======
import { operationHeaders } from '@/core/entities/operation/run-operation'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/chat/agent-chat-creates.ts

export async function createChat(options: CreateChatOptions): Promise<string> {
  const { id, opId, wsId, provider, parentId = '', surface } = options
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
