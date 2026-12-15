import type { PRLink } from '@/lib/import/parent-plan'
import { apiFetch } from '@/lib/api/fetch'
import { projectBase, repoBase } from '@/lib/project-url'
import { worktreeVerbBaseForWorkspace } from '@/lib/workspace-scope-url'
import type { OperationReply } from '@/core/entities/run-operation'

const PATCH = 'PATCH'
const JSON_HEADERS = { 'Content-Type': 'application/json' }
const IDEMPOTENCY_KEY = 'Idempotency-Key'

export const DISCARD_WORK_INIT: RequestInit = { headers: { 'Crowbar-Discard-Work': 'true' } }

export async function renameRepo(projectId: string, repoId: string, name: string): Promise<void> {
  return apiFetch(repoBase(projectId, repoId), {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify({ name }),
  })
}

export async function renameProject(projectId: string, name: string): Promise<void> {
  return apiFetch(projectBase(projectId), {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify({ name }),
  })
}

export async function deleteProject(
  projectId: string,
  opId: string,
  init?: RequestInit,
): Promise<OperationReply> {
  return apiFetch<OperationReply>(projectBase(projectId), {
    method: 'DELETE',
    ...init,
    headers: { ...init?.headers, [IDEMPOTENCY_KEY]: opId },
  })
}

export function setWorkspaceLock(wsId: string, locked: boolean | null): Promise<void> {
  return apiFetch(`${worktreeVerbBaseForWorkspace(wsId)}/lock`, {
    method: 'POST',
    headers: JSON_HEADERS,
    body: JSON.stringify({ locked }),
  })
}

export async function getRepoPullRequests(projectId: string, repoId: string): Promise<PRLink[]> {
  return apiFetch<PRLink[]>(`${repoBase(projectId, repoId)}/pull-requests`)
}

export async function importBranches(
  projectId: string,
  repoId: string,
  branches: { name: string; chatId: string; lock: boolean }[],
  opId: string,
): Promise<OperationReply> {
  return apiFetch<OperationReply>(`${repoBase(projectId, repoId)}/chats/import-batch`, {
    method: 'POST',
    headers: { ...JSON_HEADERS, [IDEMPOTENCY_KEY]: opId },
    body: JSON.stringify({ branches }),
  })
}

export async function deleteRepo(
  projectId: string,
  repoId: string,
  opId: string,
  init?: RequestInit,
): Promise<OperationReply> {
  return apiFetch<OperationReply>(repoBase(projectId, repoId), {
    method: 'DELETE',
    ...init,
    headers: { ...init?.headers, [IDEMPOTENCY_KEY]: opId },
  })
}

export function renameWorkspaceBranch(
  _projectId: string,
  _repoId: string,
  wsId: string,
  branch: string,
): Promise<void> {
  return apiFetch(`${worktreeVerbBaseForWorkspace(wsId)}/branch`, {
    method: PATCH,
    headers: JSON_HEADERS,
    body: JSON.stringify({ branch }),
  })
}
