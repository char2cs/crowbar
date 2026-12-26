import { useFileWatcherStore } from '@/features/file-system/watcher/file-watcher-store'
import { workspaceRef, writeDocument, type DocumentRef } from '@/lib/api/document/documents'
import {
  documentName,
  documentRefOf,
  documentUri,
  isUntitledRef,
} from '@/features/editor/documents/document-ref'
import {
  applyExternalText,
  documentText,
  markDocumentSaved,
  readDocumentText,
  replaceDocumentText,
  savedDocumentText,
} from '@/features/editor/documents/model/document-text'
import { clearDraft, noteDraftChanged, writeDraft } from '@/features/editor/documents/draft-store'
import {
  documentModelOpener,
  findDocumentBuffer,
} from '@/features/editor/documents/open/open-document'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { flagExternalChange } from '@/features/workspace/lib/external-buffer-sync'
import { toast } from '@/features/window/stores/notice/toast-store'
import type { PathedBuffer } from './pathed-buffer'
import { report } from '@/lib/errors/report'
import { problemOf } from '@/lib/errors/problem/problem'

export const QUIET_PERIOD_MS = 1000

class SaveQueue {
  private readonly quietTimers = new Map<string, ReturnType<typeof setTimeout>>()
  private readonly saveChains = new Map<string, Promise<boolean>>()

  cancelQuiet(uri: string): void {
    const timer = this.quietTimers.get(uri)
    if (timer === undefined) return
    clearTimeout(timer)
    this.quietTimers.delete(uri)
  }

  whenQuiet(uri: string, flush: () => void): void {
    this.cancelQuiet(uri)
    const fire = () => {
      this.quietTimers.delete(uri)
      flush()
    }
    this.quietTimers.set(uri, setTimeout(fire, QUIET_PERIOD_MS))
  }

  inOrder(bufferId: string, write: () => Promise<boolean>): Promise<boolean> {
    const previous = this.saveChains.get(bufferId) ?? Promise.resolve(true)
    const next = previous.then(write, write)
    this.saveChains.set(bufferId, next)
    void next.finally(() => this.forgetChain(bufferId, next))
    return next
  }

  private forgetChain(bufferId: string, chain: Promise<boolean>): void {
    if (this.saveChains.get(bufferId) === chain) this.saveChains.delete(bufferId)
  }
}

function createSaveQueue(): SaveQueue {
  return new SaveQueue()
}

const queue = createSaveQueue()

const SAVE_REASON = { manual: 'manual', auto: 'auto' } as const

type SaveReason = (typeof SAVE_REASON)[keyof typeof SAVE_REASON]

const WORKSPACE_AUTHORITY = 'workspace'

interface SaveOptions {
  reason: SaveReason
}

interface WritePlan {
  buffer: PathedBuffer
  ref: DocumentRef
  text: string
}

export function findEditorBuffer(bufferId: string): PathedBuffer | null {
  const buffer = windowPaneStore.getState().buffers.find((b) => b.id === bufferId)
  return buffer && isEditorContent(buffer) && buffer.path ? (buffer as PathedBuffer) : null
}

function bufferOfDocument(uri: string): PathedBuffer | null {
  const buffer = windowPaneStore
    .getState()
    .buffers.find((b) => isEditorContent(b) && b.path && documentUri(documentRefOf(b)) === uri)
  return buffer ? (buffer as PathedBuffer) : null
}

function patchEditorBuffer(bufferId: string, patch: (b: EditorContent) => EditorContent): void {
  windowPaneStore.setState((state) => ({
    buffers: state.buffers.map((b) => (b.id === bufferId && isEditorContent(b) ? patch(b) : b)),
  }))
}

function reportSaveError(error: unknown): void {
  if (/locked/i.test(problemOf(error).message)) {
    toast.error('Workspace is read-only', 'Create or switch to a child workspace to edit files.')
    return
  }
  report(error, { action: 'Failed to save file' })
}

const isWorkspaceRef = (ref: DocumentRef) => ref.authority === WORKSPACE_AUTHORITY

const isUntitled = (buffer: PathedBuffer) => buffer.isVirtual || isUntitledRef(buffer)

export function cancelPendingWrites(uri: string): void {
  queue.cancelQuiet(uri)
}

function shouldAutoSave(buffer: PathedBuffer): boolean {
  return !isUntitled(buffer) && useSettingsStore.getState().settings.autoSave
}

function flushQuietDocument(uri: string): void {
  writeDraft(uri)
  const buffer = bufferOfDocument(uri)
  if (buffer && shouldAutoSave(buffer)) void saveBuffer(buffer.id, { reason: SAVE_REASON.auto })
}

export function markDocumentDirty(uri: string): void {
  const buffer = bufferOfDocument(uri)
  if (!buffer) return
  if (buffer.isDirty !== true) patchEditorBuffer(buffer.id, (b) => ({ ...b, isDirty: true }))
  if (buffer.isPreview) windowPaneStore.getState().bufferActions.promotePreview(buffer.id)
}

export function markDocumentClean(uri: string): void {
  const buffer = bufferOfDocument(uri)
  if (buffer && buffer.isDirty !== false) {
    patchEditorBuffer(buffer.id, (b) => ({ ...b, isDirty: false }))
  }
  cancelPendingWrites(uri)
  clearDraft(uri)
}

export function noteDocumentEdited(uri: string): void {
  if (!getEditorHost()?.documents.isDirty(uri)) return
  noteDraftChanged(uri)
  queue.whenQuiet(uri, () => flushQuietDocument(uri))
}

async function formatBeforeSave(ref: DocumentRef, text: string): Promise<string | null> {
  const { formatDocumentWithLsp } = await import('@/features/editor/lsp/edit/format-buffer')
  const formatted = await formatDocumentWithLsp(ref, text)
  if (formatted !== null && documentText(ref) === text) {
    applyExternalText(ref, formatted, { saved: false })
  }
  return documentText(ref)
}

function settleHolderText(ref: DocumentRef, written: string, late: string | null): boolean {
  const text = documentText(ref)
  const untouched = text === written || text === savedDocumentText(ref)
  if (!untouched) {
    flagExternalChange(ref)
    return late === null
  }
  applyExternalText(ref, written, { saved: true })
  if (late !== null) replaceDocumentText(ref, late)
  return true
}

function adoptSavedAs(untitled: PathedBuffer, holder: EditorContent, written: string): boolean {
  const typed = documentText(documentRefOf(untitled))
  const late = typed !== null && typed !== written ? typed : null
  if (!settleHolderText(documentRefOf(holder), written, late)) return false
  patchEditorBuffer(holder.id, (b) => ({ ...b, isPreview: false }))
  windowPaneStore.getState().paneActions.replaceEditorTab(untitled.id, holder.id)
  return true
}

function syncDocumentDirty(uri: string): void {
  if (getEditorHost()?.documents.isDirty(uri)) {
    markDocumentDirty(uri)
    return
  }
  markDocumentClean(uri)
}

function reportFailedSave(error: unknown): void {
  console.error('Error saving file:', error)
  reportSaveError(error)
}

async function saveAsUntitled(buffer: PathedBuffer, content: string): Promise<boolean> {
  const target = window.prompt('Save as:', buffer.name)
  if (!target) return false
  const asked = workspaceRef(buffer.workspaceId, target)
  const open = findDocumentBuffer(asked)
  if (open && documentText(asked) !== savedDocumentText(asked)) {
    toast.error(`Save or discard changes in ${open.name} first`)
    return false
  }
  const openModel = await documentModelOpener()
  let ref: DocumentRef
  try {
    ref = await writeDocument(asked, content)
  } catch (error) {
    reportFailedSave(error)
    return false
  }
  const holder = findDocumentBuffer(ref)
  if (holder) return adoptSavedAs(buffer, holder, content)
  const untitled = documentUri(documentRefOf(buffer))
  openModel(ref, documentText(documentRefOf(buffer)) ?? content, content)
  windowPaneStore.getState().bufferActions.rebindEditorBuffer(buffer.id, ref, documentName(ref))
  getEditorHost()?.documents.release(untitled)
  clearDraft(untitled)
  const uri = documentUri(ref)
  syncDocumentDirty(uri)
  noteDocumentEdited(uri)
  return true
}

async function planWrite(bufferId: string): Promise<WritePlan | null> {
  const opened = findEditorBuffer(bufferId)
  if (!opened) return null
  if (opened.unavailable) {
    toast.error(opened.unavailable.title, opened.unavailable.message)
    return null
  }
  const ref = documentRefOf(opened)
  if (!getEditorHost()?.documents.has(documentUri(ref))) return null
  const text = await readDocumentText(ref)
  const buffer = findEditorBuffer(bufferId)
  return buffer ? { buffer, ref, text } : null
}

function textToWrite(plan: WritePlan, reason: SaveReason): Promise<string | null> | string {
  const { ref, text } = plan
  const manual = reason === SAVE_REASON.manual
  const formats = isWorkspaceRef(ref) && manual && useSettingsStore.getState().settings.formatOnSave
  return formats ? formatBeforeSave(ref, text) : text
}

async function afterWorkspaceWrite(workspaceId: string, path: string): Promise<void> {
  const { LspClient } = await import('@/features/editor/lsp/lsp-client')
  void LspClient.getInstance().documentSave(workspaceId, path)
}

async function persist(buffer: PathedBuffer, ref: DocumentRef, written: string): Promise<boolean> {
  const { path, workspaceId } = buffer
  try {
    if (isWorkspaceRef(ref)) useFileWatcherStore.getState().markPendingSave(path)
    await writeDocument(ref, written)
  } catch (error) {
    reportFailedSave(error)
    return false
  }
  markDocumentSaved(ref, written)
  if (isWorkspaceRef(ref)) await afterWorkspaceWrite(workspaceId, path)
  noteDocumentEdited(documentUri(ref))
  return true
}

async function writeToDisk(bufferId: string, { reason }: SaveOptions): Promise<boolean> {
  const plan = await planWrite(bufferId)
  if (!plan) return false
  const { buffer, ref, text } = plan
  if (isUntitled(buffer)) return reason === SAVE_REASON.manual && saveAsUntitled(buffer, text)
  if (reason === SAVE_REASON.auto && !buffer.isDirty) return true
  const written = await textToWrite(plan, reason)
  return written === null ? false : persist(buffer, ref, written)
}

export function saveBuffer(
  bufferId: string,
  options: SaveOptions = { reason: SAVE_REASON.manual },
): Promise<boolean> {
  return queue.inOrder(bufferId, () => writeToDisk(bufferId, options))
}

export async function saveActiveBuffer(): Promise<boolean> {
  const { panes, activePaneId } = windowPaneStore.getState()
  const bufferId = panes[activePaneId]?.activeEditorTabId
  if (!bufferId || !findEditorBuffer(bufferId)) return false
  return saveBuffer(bufferId)
}

async function saveInOrder(bufferIds: string[]): Promise<number> {
  const [first, ...rest] = bufferIds
  if (first === undefined) return 0
  const saved = (await saveBuffer(first)) ? 1 : 0
  return saved + (await saveInOrder(rest))
}

export function saveAllDirtyBuffers(): Promise<number> {
  const dirtyIds = windowPaneStore
    .getState()
    .buffers.filter((b): b is EditorContent => isEditorContent(b) && b.isDirty)
    .map((b) => b.id)
  return saveInOrder(dirtyIds)
}
