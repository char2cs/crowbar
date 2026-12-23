import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import type { CreateChatOptions } from '@/features/agent/api/chat/create-chat-options'
import { apiFetch } from '@/lib/api/fetch'
import { operationHeaders } from '@/core/entities/operation/list/run-operation'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'

export async function createChat(options: CreateChatOptions): Promise<string> {
  const { id, opId, wsId, provider, folderId = '', parentThreadId = '', surface } = options
  const body = JSON.stringify({
    id,
    provider,
    folder: folderId,
    parentThreadId,
    ...(surface && { surface }),
  })
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}`, {
    method: 'POST',
    headers: { ...JSON_HEADERS, ...operationHeaders(opId) },
    body,
  })
  return res.id
}
