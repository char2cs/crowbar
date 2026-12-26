import { create } from 'zustand'
import type { EditorPortalEntry } from '../../types/editor/editor-portal-entry'

type Listener = (entry: EditorPortalEntry | undefined) => void
type Claims = ReadonlyMap<string, readonly EditorPortalEntry[]>

const useEditorPortalStore = create<{ claims: Claims }>(() => ({ claims: new Map() }))

function shownOf(claims: Claims, paneId: string): EditorPortalEntry | undefined {
  const ofPane = claims.get(paneId) ?? []
  return [...ofPane].reverse().find((claim) => claim.showing) ?? ofPane.at(-1)
}

function othersOf(claims: Claims, paneId: string, node: HTMLDivElement): EditorPortalEntry[] {
  return (claims.get(paneId) ?? []).filter((claim) => claim.node !== node)
}

export function setEditorPortalEntry(paneId: string, entry: EditorPortalEntry): void {
  useEditorPortalStore.setState(({ claims }) => ({
    claims: new Map(claims).set(paneId, [...othersOf(claims, paneId, entry.node), entry]),
  }))
}

export function clearEditorPortalEntry(paneId: string, node: HTMLDivElement): void {
  const { claims } = useEditorPortalStore.getState()
  if (!claims.has(paneId)) return
  const next = new Map(claims).set(paneId, othersOf(claims, paneId, node))
  useEditorPortalStore.setState({ claims: next })
}

export function getEditorPortalEntry(paneId: string): EditorPortalEntry | undefined {
  return shownOf(useEditorPortalStore.getState().claims, paneId)
}

export function subscribeEditorPortalEntry(paneId: string, cb: Listener): () => void {
  cb(getEditorPortalEntry(paneId))
  return useEditorPortalStore.subscribe((state, previous) => {
    const entry = shownOf(state.claims, paneId)
    if (entry !== shownOf(previous.claims, paneId)) cb(entry)
  })
}
