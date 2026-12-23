import { getEditorHost } from '@/features/editor/host/editor-host'
import { report } from '@/lib/errors/report'
import type { EditorDraft } from '@/lib/persistence/editor-draft'
import { commit, getDB } from '@/lib/persistence/idb/idb'

const DRAFT_STORE = 'editor-drafts'

class UnwrittenDrafts {
  private readonly uris = new Set<string>()

  add(uri: string): void {
    this.uris.add(uri)
  }

  forget(written: readonly string[]): void {
    for (const uri of written) this.uris.delete(uri)
  }

  all(): string[] {
    return [...this.uris]
  }
}

function createUnwrittenDrafts(): UnwrittenDrafts {
  return new UnwrittenDrafts()
}

const unwritten = createUnwrittenDrafts()

function draftOf(uri: string): EditorDraft | null {
  const documents = getEditorHost()?.documents
  if (!documents?.isDirty(uri)) return null
  const text = documents.text(uri)
  const savedText = documents.savedText(uri)
  if (text === null || savedText === null) return null
  return { uri, text, savedText, updatedAt: Date.now() }
}

function persist(uris: readonly string[]): void {
  unwritten.forget(uris)
  const drafts = uris.map(draftOf).filter((d): d is EditorDraft => d !== null)
  void putDrafts(drafts).catch((err: unknown) => report(err, { action: 'Keep the unsaved draft' }))
}

export function noteDraftChanged(uri: string): void {
  unwritten.add(uri)
}

export function writeDraft(uri: string): void {
  persist([uri])
}

export function clearDraft(uri: string): void {
  unwritten.forget([uri])
  void getDB()
    .then((db) => db.delete(DRAFT_STORE, uri))
    .catch((err: unknown) => report(err, { action: 'Discard the saved draft' }))
}

function flushDrafts(): void {
  persist(unwritten.all())
}

export async function loadDrafts(): Promise<Map<string, EditorDraft>> {
  const db = await getDB()
  const drafts = await db.getAll(DRAFT_STORE)
  return new Map(drafts.map((draft) => [draft.uri, draft]))
}

export async function loadDraft(uri: string): Promise<EditorDraft | undefined> {
  return (await getDB()).get(DRAFT_STORE, uri)
}

export async function putDrafts(drafts: readonly EditorDraft[]): Promise<void> {
  if (drafts.length === 0) return
  const db = await getDB()
  const tx = db.transaction(DRAFT_STORE, 'readwrite')
  await commit(tx, () => Promise.all(drafts.map((draft) => tx.store.put(draft))))
}

if (typeof window !== 'undefined') {
  window.addEventListener('pagehide', flushDrafts)
}
