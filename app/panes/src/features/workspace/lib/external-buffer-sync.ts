import { isNotFoundError } from '@/lib/errors/problem/api-error'
import { holding as streamHolds, holdScope, onSignal, watchScope } from '@/core/stream/stream'
import {
  readDocument,
  readDocumentFromDisk,
  WatchRefusal,
  type DocumentRef,
} from '@/lib/api/document/documents'
import type { Problem } from '@/lib/errors/problem/problem'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  documentName,
  documentRefOf,
  documentUri,
  sameDocument,
} from '@/features/editor/documents/registry/document-ref'
import {
  applyExternalText,
  documentSaveMark,
  documentText,
  isDocumentDirty,
  savedDocumentText,
} from '@/features/editor/documents/model/document-text'
import {
  awaitsRetry,
  documentRefusal,
  openFailure,
  setDocumentUnavailable,
} from '@/features/editor/documents/open/open-document'
import { getEditorHost, releaseWithDocument } from '@/features/editor/host/editor-host'
import { useFileWatcherStore } from '@/features/file-system/controllers/file-watcher-store'
import {
  isEditorContent,
  isPersistableContent,
  type PaneContent,
} from '@/features/panes/types/content/pane-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { toast } from '@/features/window/stores/notice/toast-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const HOST_AUTHORITY = 'host'

type HostRef = Extract<DocumentRef, { authority: typeof HOST_AUTHORITY }>

const holding = (ref: DocumentRef) => (b: PaneContent) =>
  isEditorContent(b) && !b.isVirtual && sameDocument(documentRefOf(b), ref)

export function flagExternalChange(ref: DocumentRef): void {
  const holder = windowPaneStore.getState().buffers.find(holding(ref))
  if (!holder || !isEditorContent(holder)) return
  const needsFlag = holder.isDirty && !holder.hasExternalChange
  if (!needsFlag) return
  windowPaneStore.setState((state) => ({
    buffers: state.buffers.map((b) =>
      b.id === holder.id && isEditorContent(b) ? { ...b, hasExternalChange: true } : b,
    ),
  }))
  toast.warning(
    `${holder.name} changed on disk`,
    'Your unsaved changes are kept. Saving will overwrite the on-disk version.',
  )
}

export function takeDiskText(ref: DocumentRef, disk: string, since: number): void {
  const text = documentText(ref)
  if (text === null || documentSaveMark(ref) !== since) return
  if (!isDocumentDirty(ref)) return applyExternalText(ref, disk, { saved: true })
  if (disk !== savedDocumentText(ref) && disk !== text) flagExternalChange(ref)
}

export async function syncBufferWithDisk(ref: DocumentRef): Promise<void> {
  const { pendingSaves, clearPendingSave } = useFileWatcherStore.getState()
  if (pendingSaves.has(ref.path)) {
    clearPendingSave(ref.path)
    return
  }
  const buffer = windowPaneStore.getState().buffers.find(holding(ref))
  if (!buffer || !isEditorContent(buffer)) return
  if (buffer.isDirty && buffer.hasExternalChange) return
  const since = documentSaveMark(ref)
  const disk = await readDocumentFromDisk(ref)
  if (disk !== null) takeDiskText(ref, disk, since)
}

const changesText = (frame: unknown) => {
  const type = (frame as { type?: unknown } | null)?.type
  return type === 'modified' || type === 'created'
}

const docScope = (ref: HostRef) => `doc:${ref.path}`

class HostDocumentFollow {
  private armed = false
  private stopped = false
  private stopWatch: (() => void) | undefined
  private stopSignals: (() => void) | undefined
  private release: (() => void) | undefined

  constructor(
    private readonly ref: HostRef,
    private readonly scope: string,
    private readonly settle: {
      resolve: (stop: () => void) => void
      reject: (reason: unknown) => void
    },
  ) {}

  start() {
    this.stopSignals = onSignal(LOCAL_HOST.id, this.scope, 'file_change', (frame) => {
      if (changesText(frame)) void syncBufferWithDisk(this.ref)
    })
    this.stopWatch = watchScope(LOCAL_HOST.id, this.scope, {
      synced: () => this.onSynced(),
      refused: (problem) => this.onRefused(problem),
    })
    this.release = holdScope(LOCAL_HOST.id, this.scope)
  }

  private readonly stop = () => {
    if (this.stopped) return
    this.stopped = true
    this.stopWatch?.()
    this.stopSignals?.()
    this.release?.()
  }

  private onSynced() {
    if (this.armed) return void syncBufferWithDisk(this.ref)
    this.armed = true
    this.settle.resolve(this.stop)
  }

  private onRefused(problem: Problem | undefined) {
    this.stop()
    if (this.armed) return void warnNotFollowing(this.ref, problem)
    this.settle.reject(new WatchRefusal(problem ?? refusedProblem(this.scope)))
  }
}

function refusedProblem(scope: string): Problem {
  return { code: 'internal', message: `${scope} was refused` }
}

function warnNotFollowing(ref: HostRef, problem: Problem | undefined) {
  toast.warning(`Not following changes to ${documentName(ref)}`, refusedWhy(problem))
}

export function followHostDocument(ref: HostRef): Promise<() => void> {
  const scope = docScope(ref)
  return new Promise((resolve, reject) =>
    new HostDocumentFollow(ref, scope, { resolve, reject }).start(),
  )
}

function refusedWhy(problem: Problem | undefined): string {
  return problem?.code === 'watch_limit'
    ? 'The OS has no file watches left.'
    : "Crowbar can't watch this file right now."
}

async function followAgain(ref: HostRef): Promise<void> {
  let unwatch: () => void
  try {
    unwatch = await followHostDocument(ref)
  } catch {
    return
  }
  releaseWithDocument(documentUri(ref), unwatch)
  await syncBufferWithDisk(ref)
}

function heldUnwatched(buffer: EditorContent): boolean {
  const ref = documentRefOf(buffer)
  return (
    ref.authority === HOST_AUTHORITY &&
    !!getEditorHost()?.documents.has(documentUri(ref)) &&
    !streamHolds(LOCAL_HOST.id, docScope(ref))
  )
}

export async function refollowHostDocument(buffer: EditorContent): Promise<void> {
  const ref = documentRefOf(buffer)
  if (ref.authority === HOST_AUTHORITY && heldUnwatched(buffer)) await followAgain(ref)
}

export async function reconcileWorkspaceDocuments(workspaceId: string): Promise<void> {
  const refusals = new Map<string, string>()
  const buffers = windowPaneStore
    .getState()
    .buffers.filter(
      (b): b is EditorContent =>
        isEditorContent(b) &&
        (b.authority === HOST_AUTHORITY
          ? awaitsRetry(b) || heldUnwatched(b)
          : b.workspaceId === workspaceId && (isPersistableContent(b) || awaitsRetry(b))),
    )
  await Promise.allSettled(buffers.map((buffer) => reconcileDocument(buffer, refusals)))
  for (const [title, message] of refusals) toast.error(title, message)
}

async function reconcileDocument(buffer: EditorContent, refusals: Map<string, string>) {
  const ref = documentRefOf(buffer)
  if (awaitsRetry(buffer)) {
    const { retryDocument } = await import('@/features/editor/documents/open/restore-documents')
    await retryDocument(buffer)
    return
  }
  if (ref.authority === HOST_AUTHORITY) return followAgain(ref)
  if (savedDocumentText(ref) === null) return
  const disk = await readDiskText(ref, buffer, refusals)
  if (disk === null) return
  setDocumentUnavailable(ref, null)
  if (disk !== savedDocumentText(ref)) await syncBufferWithDisk(ref)
}

async function readDiskText(
  ref: DocumentRef,
  buffer: EditorContent,
  refusals: Map<string, string>,
): Promise<string | null> {
  try {
    return (await readDocument(ref)).text
  } catch (err) {
    noteReadFailure(ref, buffer, refusals, err)
    return null
  }
}

function noteReadFailure(
  ref: DocumentRef,
  buffer: EditorContent,
  refusals: Map<string, string>,
  err: unknown,
) {
  const refusal = documentRefusal(err)
  if (refusal) return void refusals.set(refusal.title, refusal.message)
  if (isNotFoundError(err) && !buffer.isDirty) setDocumentUnavailable(ref, openFailure(ref, err))
}
