import { create } from 'zustand'
import type { EditorPortalEntry } from '../../types/editor/editor-portal-entry'

type Listener = (entry: EditorPortalEntry | undefined) => void

const useEditorPortalStore = create<{ entries: ReadonlyMap<string, EditorPortalEntry> }>(() => ({
  entries: new Map(),
}))

export function setEditorPortalEntry(paneId: string, entry: EditorPortalEntry): void {
  useEditorPortalStore.setState((state) => ({ entries: new Map(state.entries).set(paneId, entry) }))
}

export function clearEditorPortalEntry(paneId: string): void {
  const { entries } = useEditorPortalStore.getState()
  if (!entries.has(paneId)) return
  const next = new Map(entries)
  next.delete(paneId)
  useEditorPortalStore.setState({ entries: next })
}

export function getEditorPortalEntry(paneId: string): EditorPortalEntry | undefined {
  return useEditorPortalStore.getState().entries.get(paneId)
}

export function subscribeEditorPortalEntry(paneId: string, cb: Listener): () => void {
  cb(getEditorPortalEntry(paneId))
  return useEditorPortalStore.subscribe((state, previous) => {
    const entry = state.entries.get(paneId)
    if (entry !== previous.entries.get(paneId)) cb(entry)
  })
}
