import { Suspense, useCallback, useMemo, useRef, useSyncExternalStore } from 'react'
import { createPortal } from 'react-dom'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import {
  getEditorPortalEntry,
  subscribeEditorPortalEntry,
} from '@/features/panes/lib/buffer/editor-portal-registry'
import { EditorPane } from './editor-pane'

const ID_DELIM = '\u0000'
const EDITOR = 'editor'
const EMPTY_IDS: string[] = []

function editorHostPaneIdsKey(state: WindowPaneState): string {
  const bufferTypeById = new Map(state.buffers.map((b) => [b.id, b.type]))
  const hasEditorTab = (pane: PaneGroup) =>
    pane.editorTabIds.some((id) => bufferTypeById.get(id) === EDITOR)
  const paneIds = Object.keys(state.panes).filter((paneId) => hasEditorTab(state.panes[paneId]))
  return paneIds.sort().join(ID_DELIM)
}

function useEditorHostPaneIds(): string[] {
  const key = useStore(windowPaneStore, editorHostPaneIdsKey)
  return useMemo(() => (key ? key.split(ID_DELIM) : EMPTY_IDS), [key])
}

function EditorHostSlot({ paneId }: { paneId: string }) {
  const entry = useSyncExternalStore(
    useCallback((cb) => subscribeEditorPortalEntry(paneId, cb), [paneId]),
    () => getEditorPortalEntry(paneId),
  )

  const lastNodeRef = useRef<HTMLDivElement | null>(null)
  const lastShownRef = useRef<string | null>(null)
  const lastActiveSurfaceRef = useRef(false)
  if (entry) {
    lastNodeRef.current = entry.node
    lastActiveSurfaceRef.current = entry.isActiveSurface
    if (entry.activeEditorBufferId) lastShownRef.current = entry.activeEditorBufferId
  }
  const node = lastNodeRef.current
  const shown = lastShownRef.current

  if (!node || !shown) return null

  return createPortal(
    <Suspense fallback={null}>
      <EditorPane paneId={paneId} bufferId={shown} isActiveSurface={lastActiveSurfaceRef.current} />
    </Suspense>,
    node,
  )
}

export function EditorHostRegistry() {
  const paneIds = useEditorHostPaneIds()
  return (
    <>
      {paneIds.map((paneId) => (
        <EditorHostSlot key={paneId} paneId={paneId} />
      ))}
    </>
  )
}
