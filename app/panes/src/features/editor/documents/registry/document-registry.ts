import type { DocumentRef } from '@/lib/api/document/documents'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import type { DocumentListener } from '@/features/editor/documents/registry/document-listener'
import type { IModelLike } from '@/features/editor/documents/model/i-model-like'
import type { MonacoModelApi } from '@/features/editor/documents/model/monaco-model-api'

interface OpenDocument {
  model: IModelLike
  savedText: string
  savedVersionId: number
  dirty: boolean
  saveMark: number
  subscription: { dispose(): void }
}

type Listeners = Map<string, Set<() => void>>

function addTo(listeners: Listeners, uri: string, fn: () => void): () => void {
  const set = listeners.get(uri) ?? new Set()
  listeners.set(uri, set.add(fn))
  return () => {
    set.delete(fn)
    if (set.size === 0 && listeners.get(uri) === set) listeners.delete(uri)
  }
}

function callAll(listeners: Listeners, uri: string): void {
  for (const fn of [...(listeners.get(uri) ?? [])]) fn()
}

export class DocumentRegistry {
  private docs = new Map<string, OpenDocument>()
  private writers: Listeners = new Map()
  private externals: Listeners = new Map()
  private openListeners = new Set<(uri: string) => void>()
  private saves = 0

  constructor(
    private api: MonacoModelApi,
    private listener: DocumentListener,
  ) {}

  open(ref: DocumentRef, languageId: string, text: string, savedText = text): IModelLike {
    const uri = documentUri(ref)
    const existing = this.docs.get(uri)
    if (existing) return existing.model
    const adopted = this.api.getModel(uri)
    if (adopted && adopted.getValue() !== text) adopted.replaceAll(text)
    const model = adopted ?? this.api.createModel(text, languageId, uri)
    const clean = text === savedText
    const doc: OpenDocument = {
      model,
      savedText,
      savedVersionId: clean ? model.getAlternativeVersionId() : -1,
      dirty: !clean,
      saveMark: ++this.saves,
      subscription: model.onDidChangeContent(() => this.changed(uri, doc)),
    }
    this.docs.set(uri, doc)
    this.listener.opened(uri, ref)
    for (const fn of [...this.openListeners]) fn(uri)
    return model
  }

  release(uri: string): void {
    const doc = this.docs.get(uri)
    if (!doc) return
    this.docs.delete(uri)
    doc.subscription.dispose()
    this.listener.released(uri)
    doc.model.dispose()
  }

  has(uri: string): boolean {
    return this.docs.has(uri)
  }

  get(uri: string): IModelLike | null {
    return this.docs.get(uri)?.model ?? null
  }

  text(uri: string): string | null {
    callAll(this.writers, uri)
    return this.docs.get(uri)?.model.getValue() ?? null
  }

  savedText(uri: string): string | null {
    return this.docs.get(uri)?.savedText ?? null
  }

  isDirty(uri: string): boolean {
    return this.docs.get(uri)?.dirty ?? false
  }

  saveMark(uri: string): number {
    return this.docs.get(uri)?.saveMark ?? -1
  }

  markSaved(uri: string, text: string): void {
    const doc = this.docs.get(uri)
    if (!doc) return
    doc.savedText = text
    doc.savedVersionId = doc.model.getValue() === text ? doc.model.getAlternativeVersionId() : -1
    doc.saveMark = ++this.saves
    this.settleDirty(uri, doc)
  }

  replace(uri: string, text: string): void {
    const model = this.docs.get(uri)?.model
    if (model && model.getValue() !== text) model.replaceAll(text)
  }

  applyExternalSaved(uri: string, text: string): void {
    const doc = this.docs.get(uri)
    if (!doc) return
    if (doc.model.getValue() === text && doc.savedText === text) return
    doc.savedText = text
    if (doc.model.getValue() !== text) doc.model.replaceAllKeepingSelections(text)
    this.markSaved(uri, text)
    callAll(this.externals, uri)
  }

  applyExternalUnsaved(uri: string, text: string): void {
    const doc = this.docs.get(uri)
    if (!doc || doc.model.getValue() === text) return
    doc.model.replaceAllKeepingSelections(text)
    callAll(this.externals, uri)
  }

  registerPendingWriter(uri: string, flush: () => void): () => void {
    return addTo(this.writers, uri, flush)
  }

  onDidOpen(listener: (uri: string) => void): () => void {
    this.openListeners.add(listener)
    return () => {
      this.openListeners.delete(listener)
    }
  }

  onDidApplyExternal(uri: string, listener: () => void): () => void {
    return addTo(this.externals, uri, listener)
  }

  private changed(uri: string, doc: OpenDocument): void {
    this.settleDirty(uri, doc)
    this.listener.contentChanged(uri)
  }

  private settleDirty(uri: string, doc: OpenDocument): void {
    const { model, savedText } = doc
    const dirty =
      model.getAlternativeVersionId() !== doc.savedVersionId &&
      !(model.getValueLength() === savedText.length && model.getValue() === savedText)
    if (dirty === doc.dirty) return
    doc.dirty = dirty
    const notify = dirty ? this.listener.becameDirty : this.listener.becameClean
    notify.call(this.listener, uri)
  }
}
