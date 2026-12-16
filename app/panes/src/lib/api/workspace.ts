import { apiFetch } from '@/lib/api/fetch'
import { operationHeaders, type OperationReply } from '@/core/entities/run-operation'
import { worktreeVerbBaseForWorkspace } from '@/lib/workspace-scope-url'

async function worktreeOp(wsId: string, verb: string, opId: string, body?: unknown) {
  return apiFetch<OperationReply>(`${worktreeVerbBaseForWorkspace(wsId)}/${verb}`, {
    method: 'POST',
    headers: {
      ...operationHeaders(opId),
      ...(body !== undefined && { 'Content-Type': 'application/json' }),
    },
    ...(body !== undefined && { body: JSON.stringify(body) }),
  })
}

export function detachHolder(wsId: string, opId: string): Promise<OperationReply> {
  return worktreeOp(wsId, 'detach-holder', opId)
}
