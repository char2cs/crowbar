import { isNotFoundError } from '@/lib/errors/api-error'
import { readDocument, type DocumentRef } from '@/lib/api/documents'
import { readSelect, selectRepos } from '@/core/entities/select'
import { workspaceNames } from '@/lib/workspace/workspace-branch'
import {
  getEditorHost,
  releaseWithDocument,
  reopenDocument,
} from '@/features/editor/host/editor-host'
import { markDocumentClean, markDocumentDirty } from '@/features/editor/lib/buffer-save'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isEditorContent } from '@/features/panes/types/pane-content'
import type { DocumentUnavailable } from '@/features/panes/types/document-unavailable'
import type { EditorContent } from '@/features/panes/types/editor-content'
import { toast } from '@/features/window/stores/toast-store'
import {
  flagExternalChange,
  followHostDocument,
  takeDiskText,
} from '@/features/workspace/lib/external-buffer-sync'
import { documentSaveMark, documentText, isDocumentDirty } from './document-text'
import { documentName, documentRefOf, documentUri } from './document-ref'
import { clearDraft, loadDraft, loadDrafts, type EditorDraft } from './draft-store'
import {
  documentModelOpener,
  findDocumentBuffer,
  openFailure,
  setDocumentUnavailable,
  watchRefusal,
  type OpenDocumentModel,
} from './open-document'

type Failure = DocumentUnavailable & { path: string; workspaceId: string }
type Failures = Failure[]
type DiskRead = { disk: string; ref: DocumentRef }
type FailedRead = { error: unknown }
type Read = DiskRead | FailedRead

interface Restore {
  buffer: EditorContent
  draft: EditorDraft | undefined
  openModel: OpenDocumentModel
  failures: Failures
}

const isDiskRead = (read: Read): read is DiskRead => 'disk' in read

const failure = (ref: DocumentRef, reason: DocumentUnavailable): Failure => ({
  ...reason,
  path: ref.path,
  workspaceId: ref.authority === 'workspace' ? ref.workspaceId : '',
})

const unsaved = (draft: EditorDraft | undefined, disk?: string | null): draft is EditorDraft =>
  !!draft && draft.text !== draft.savedText && draft.text !== disk

const stillOpen = (buffer: EditorContent) =>
  windowPaneStore.getState().buffers.some((b) => b.id === buffer.id)

class RestoreWatch {
  refused: { refusal: unknown } | null = null
  private unwatch: (() => void) | null = null

  constructor(private readonly openModel: OpenDocumentModel) {}

  async follow(ref: DocumentRef & { authority: 'host' }): Promise<void> {
    try {
      this.unwatch = await followHostDocument(ref)
    } catch (refusal) {
      this.refused = { refusal }
    }
  }

  open: OpenDocumentModel = (opened, text, savedText) => {
    this.openModel(opened, text, savedText)
    if (this.unwatch) releaseWithDocument(documentUri(opened), this.unwatch)
    this.unwatch = null
  }

  end(): void {
    this.unwatch?.()
    this.unwatch = null
  }
}

async function watchFor(
  buffer: EditorContent,
  openModel: OpenDocumentModel,
): Promise<RestoreWatch> {
  const ref = documentRefOf(buffer)
  const watch = new RestoreWatch(openModel)
  if (ref.authority !== 'host') return watch
  if (!getEditorHost()?.documents.has(documentUri(ref))) await watch.follow(ref)
  return watch
}

async function restoreDocument(restore: Restore): Promise<void> {
  const watch = await watchFor(restore.buffer, restore.openModel)
  try {
    await loadDocument(restore, watch)
  } finally {
    watch.end()
  }
}

async function readFor(buffer: EditorContent, ref: DocumentRef): Promise<Read> {
  if (buffer.isVirtual) return { disk: '', ref }
  return readDocument(ref).then(
    (doc) => ({ disk: doc.text, ref: doc.ref }),
    (error: unknown) => ({ error }),
  )
}

function missingFile(read: Read): boolean {
  return !isDiskRead(read) && isNotFoundError(read.error)
}

function refuseWatch(restore: Restore, read: Read, watch: RestoreWatch, disk: string | null) {
  const { draft, failures } = restore
  const ref = documentRefOf(restore.buffer)
  if (!watch.refused) return false
  if (!unsaved(draft, disk)) {
    const reason = watchRefusal(ref, read, watch.refused.refusal)
    failures.push(failure(ref, reason))
    setDocumentUnavailable(ref, reason)
    return true
  }
  if (isDiskRead(read) || missingFile(read)) {
    const notFollowing = { title: 'Not following changes on disk', message: documentName(ref) }
    failures.push(failure(ref, notFollowing))
  }
  return false
}

function failOnRead(restore: Restore, read: FailedRead): boolean {
  const { draft, failures } = restore
  const ref = documentRefOf(restore.buffer)
  const reason = openFailure(ref, read.error)
  if (!isNotFoundError(read.error)) failures.push(failure(ref, reason))
  if (unsaved(draft)) {
    setDocumentUnavailable(ref, null)
    return false
  }
  setDocumentUnavailable(ref, reason)
  return true
}

async function loadDocument(restore: Restore, watch: RestoreWatch): Promise<void> {
  const { buffer, draft } = restore
  const ref = documentRefOf(buffer)
  const since = documentSaveMark(ref)
  const read = await readFor(buffer, ref)
  if (!stillOpen(buffer)) return
  if (isDiskRead(read)) setDocumentUnavailable(ref, null)
  if (getEditorHost()?.documents.has(documentUri(ref)))
    return meetOpenDocument(restore, read, since)
  if (!isDiskRead(read) && failOnRead(restore, read)) return
  const disk = isDiskRead(read) ? read.disk : null
  if (refuseWatch(restore, read, watch, disk)) return
  if (!unsaved(draft, disk)) {
    watch.open(ref, disk ?? '')
    return settle(buffer, draft)
  }
  watch.open(ref, draft.text, draft.savedText)
  settle(buffer, draft)
  if (disk !== null && disk !== draft.savedText) flagExternalChange(ref)
}

function meetOpenDocument(restore: Restore, read: Read, since: number): void {
  const { buffer, draft, openModel } = restore
  const ref = documentRefOf(buffer)
  adoptDraft(buffer, draft, openModel)
  if (isDiskRead(read)) {
    if (!buffer.isVirtual) takeDiskText(ref, read.disk, since)
    return
  }
  if (findDocumentBuffer(ref)?.unavailable && !isDocumentDirty(ref)) {
    setDocumentUnavailable(ref, openFailure(ref, read.error))
  }
}

function noteUnrestoredDraft(ref: DocumentRef, draft: EditorDraft | undefined, failures: Failures) {
  if (!unsaved(draft, documentText(ref))) return
  const reason = { title: 'Unsaved changes not restored', message: documentName(ref) }
  failures.push(failure(ref, reason))
}

function recoverRestore(restore: Restore, error: unknown): void {
  const { buffer, draft, failures } = restore
  const ref = documentRefOf(buffer)
  if (!stillOpen(buffer)) return
  if (getEditorHost()?.documents.has(documentUri(ref))) {
    console.error('Restoring a document failed:', error)
    noteUnrestoredDraft(ref, draft, failures)
    return
  }
  const reason = openFailure(ref, error)
  failures.push(failure(ref, reason))
  setDocumentUnavailable(ref, reason)
}

async function failSafe(restore: Restore, run: () => Promise<void> | void): Promise<void> {
  try {
    await run()
  } catch (error) {
    recoverRestore(restore, error)
  }
}

function adoptDraft(
  buffer: EditorContent,
  draft: EditorDraft | undefined,
  openModel: OpenDocumentModel,
): void {
  const ref = documentRefOf(buffer)
  const uri = documentUri(ref)
  const documents = getEditorHost()?.documents
  const disk = documents?.savedText(uri)
  if (!unsaved(draft, disk) || documents?.isDirty(uri)) return settle(buffer, draft)
  reopenDocument(uri, () => openModel(ref, draft.text, draft.savedText))
  settle(buffer, draft)
  if (disk !== draft.savedText) flagExternalChange(ref)
}

function settle(buffer: EditorContent, draft: EditorDraft | undefined): void {
  const uri = documentUri(documentRefOf(buffer))
  const documents = getEditorHost()?.documents
  if (!documents?.has(uri)) return
  const dirty = documents.isDirty(uri)
  const hasState = dirty || draft || buffer.isDirty
  if (!hasState) return
  if (dirty) {
    markDocumentDirty(uri)
    return
  }
  markDocumentClean(uri)
}

const tail = (path: string, n: number) => path.split('/').slice(-n).join('/')

function fileLabel({ message, path }: Failure, kind: Failures): string {
  if (!`/${path}`.endsWith(`/${message}`)) return message
  const clashes = (n: number) =>
    kind.some((f) => f.message === message && f.path !== path && tail(f.path, n) === tail(path, n))
  let n = 1
  while (n < path.split('/').length && clashes(n)) n++
  return tail(path, n)
}

function failureLabel(failure: Failure, kind: Failures, names: Map<string, string>): string {
  const label = fileLabel(failure, kind)
  const twin = kind.some((f) => f.path === failure.path && f.workspaceId !== failure.workspaceId)
  return twin ? `${label} (${names.get(failure.workspaceId) ?? failure.workspaceId})` : label
}

function sayFailures(failures: Failures): void {
  const kinds = new Map<string, Failures>()
  for (const failure of failures) {
    kinds.set(failure.title, [...(kinds.get(failure.title) ?? []), failure])
  }
  for (const [title, kind] of kinds) {
    const ids = [...new Set(kind.map((f) => f.workspaceId))]
    const names = workspaceNames(readSelect(selectRepos), ids)
    const labels = new Set(kind.map((failure) => failureLabel(failure, kind, names)))
    toast.error(title, [...labels].join(', '))
  }
}

function failAll(buffers: EditorContent[], error: unknown): void {
  const failed = buffers.filter(
    (b) => stillOpen(b) && !getEditorHost()?.documents.has(documentUri(documentRefOf(b))),
  )
  const failures: Failures = failed.map((b) => {
    const ref = documentRefOf(b)
    const reason = openFailure(ref, error)
    setDocumentUnavailable(ref, reason)
    return failure(ref, reason)
  })
  sayFailures(failures)
}

export async function restoreDocuments(): Promise<void> {
  const buffers = windowPaneStore
    .getState()
    .buffers.filter((b): b is EditorContent => isEditorContent(b) && !!b.path)
  const held = new Set(buffers.map((b) => documentUri(documentRefOf(b))))
  let loaded: [OpenDocumentModel | null, Map<string, EditorDraft>]
  try {
    loaded = await Promise.all([buffers.length > 0 ? documentModelOpener() : null, loadDrafts()])
  } catch (error) {
    return failAll(buffers, error)
  }
  const [openModel, drafts] = loaded
  for (const uri of drafts.keys()) if (!held.has(uri)) clearDraft(uri)
  if (!openModel) return
  const failures: Failures = []
  const restores = buffers.map((buffer) => {
    const uri = documentUri(documentRefOf(buffer))
    const draft = drafts.get(uri)
    const restore = { buffer, draft, openModel, failures }
    return failSafe(restore, () =>
      getEditorHost()?.documents.has(uri)
        ? adoptDraft(buffer, draft, openModel)
        : restoreDocument(restore),
    )
  })
  await Promise.all(restores)
  sayFailures(failures)
}

export async function retryDocument(buffer: EditorContent): Promise<DocumentUnavailable | null> {
  const ref = documentRefOf(buffer)
  try {
    const [openModel, draft] = await Promise.all([
      documentModelOpener(),
      loadDraft(documentUri(ref)),
    ])
    const restore = { buffer, draft, openModel, failures: [] }
    await failSafe(restore, () => restoreDocument(restore))
  } catch (error) {
    setDocumentUnavailable(ref, openFailure(ref, error))
  }
  const now = windowPaneStore.getState().buffers.find((b) => b.id === buffer.id)
  return (now && isEditorContent(now) && now.unavailable) || null
}
