import type { ActionCall } from '@/lib/api/extension/action-call'
import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { hostIdForProject } from '@/lib/host/host-resolve'

function headersOf(operationId?: string): Record<string, string> {
  const json = { 'Content-Type': 'application/json' }
  return operationId === undefined ? json : { ...json, 'Idempotency-Key': operationId }
}

function requestOf(call: ActionCall): RequestInit {
  const { action, origin, spaceId, folderId, threadId, values, consent, resumeConsent } = call
  const body = { id: action, origin, values, consent, resumeConsent, spaceId, folderId, threadId }
  return { method: 'POST', headers: headersOf(call.operationId), body: JSON.stringify(body) }
}

export function runAction<T>(call: ActionCall): Promise<T> {
  const path = `/v1/ext/${encodeURIComponent(call.extensionId)}/action`
  return apiFetch<T>(qualify(hostIdForProject(call.spaceId), path), requestOf(call))
}
