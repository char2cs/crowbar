import { apiFetch } from '@/lib/api/fetch'
import { isSpaceKey } from '@/core/entities/entity/space-of-key'
import { hostIdForWorkspace } from '@/lib/host/host-resolve'
import { qualify } from '@/lib/host/host-path'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import type { DocumentRead } from '@/lib/api/document/document-read'
import type { DocumentRef } from '@/lib/api/document/document-ref'
import type { DocumentTarget } from '@/lib/api/document/document-target'
import { decodeFileContent } from '@/lib/api/document/file-content-encoding'
import type { FileContentPayload } from '@/lib/api/document/file-content-payload'
import { WatchRefusal } from '@/lib/api/watch-refusal'
import { problemOf } from '@/lib/errors/problem/problem'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { reportBackground } from '@/lib/errors/report'

export type { DocumentRead } from '@/lib/api/document/document-read'
export type { DocumentRef } from '@/lib/api/document/document-ref'
export type { DocumentTarget } from '@/lib/api/document/document-target'
export { WatchRefusal } from '@/lib/api/watch-refusal'

const WORKSPACE = 'workspace'
const HOST = 'host'

export function workspaceRef(workspaceId: string, path: string): DocumentRef {
  return { authority: WORKSPACE, workspaceId, path }
}

export function isWatchLimit(refusal: unknown): boolean {
  return refusal instanceof WatchRefusal && refusal.problem.code === 'watch_limit'
}

export const HOST_DOCUMENT_TRANSPORT_CODE = 'host_document_requires_local_transport'

export const DAEMON_STATE_DOCUMENT_CODE = 'daemon_state_document'

const DOCUMENTS = '/v1/documents/content'

function toRef(wire: DocumentRef & { workspaceId?: string }): DocumentRef {
  return wire.authority === WORKSPACE
    ? { authority: WORKSPACE, workspaceId: wire.workspaceId ?? '', path: wire.path }
    : { authority: HOST, path: wire.path }
}

interface Wire {
  workspaceId?: string
  path: string
}

const isRootFile = (ref: DocumentRef) => ref.authority === WORKSPACE && isSpaceKey(ref.workspaceId)

function wireOf(ref: DocumentRef): Wire {
  if (ref.authority === HOST) return { path: ref.path }
  if (!isRootFile(ref)) return { workspaceId: ref.workspaceId, path: ref.path }
  const root = workspaceRootPath(ref.workspaceId) ?? ''
  return { path: `${root.replace(/\/+$/, '')}/${ref.path}` }
}

const isAbsolute = (target: DocumentTarget): target is { absolutePath: string } =>
  'absolutePath' in target

function contentOf(target: DocumentTarget): string {
  if (isAbsolute(target)) return DOCUMENTS
  if (target.authority !== WORKSPACE || !isRootFile(target)) return DOCUMENTS
  return qualify(hostIdForWorkspace(target.workspaceId), DOCUMENTS)
}

function query(target: DocumentTarget): string {
  if (isAbsolute(target)) return `path=${encodeURIComponent(target.absolutePath)}`
  const { workspaceId, path } = wireOf(target)
  const at = `path=${encodeURIComponent(path)}`
  return workspaceId ? `workspace=${encodeURIComponent(workspaceId)}&${at}` : at
}

export async function readDocument(target: DocumentTarget): Promise<DocumentRead> {
  const doc = await apiFetch<DocumentRef & FileContentPayload>(
    `${contentOf(target)}?${query(target)}`,
  )
  const asked = isAbsolute(target) || !isRootFile(target) ? toRef(doc) : target
  return { ref: asked, text: decodeFileContent(doc) }
}

export const PREVIEW_ABSENT: readonly ProblemCode[] = [
  'not_found',
  'forbidden',
  HOST_DOCUMENT_TRANSPORT_CODE,
]

export async function readDocumentFromDisk(
  target: DocumentTarget,
  absent: readonly ProblemCode[] = ['not_found'],
): Promise<string | null> {
  try {
    return (await readDocument(target)).text
  } catch (err) {
    if (!absent.includes(problemOf(err).code))
      reportBackground(err, { action: 'Read the file from disk' })
    return null
  }
}

export async function writeDocument(
  ref: DocumentRef,
  content: string,
  opts?: { encoding: 'base64' },
): Promise<DocumentRef> {
  const written = await apiFetch<DocumentRef>(contentOf(ref), {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...wireOf(ref), content, ...opts }),
  })
  return isRootFile(ref) ? ref : toRef(written)
}
