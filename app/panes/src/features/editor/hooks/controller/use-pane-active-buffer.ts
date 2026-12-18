import { useCallback } from 'react'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { documentRefOf } from '@/features/editor/documents/registry/document-ref'

function activeEditorBuffer(state: WindowPaneState, paneId: string) {
  const id = state.panes[paneId]?.activeEditorTabId
  const buffer = id ? state.buffers.find((b) => b.id === id) : undefined
  return buffer && isEditorContent(buffer) ? buffer : null
}

export function usePaneDocumentSelector(paneId: string) {
  return useCallback(
    (state: WindowPaneState) => {
      const buffer = activeEditorBuffer(state, paneId)
      return buffer?.path ? { doc: documentRefOf(buffer) } : null
    },
    [paneId],
  )
}

export function usePaneActiveBufferId(paneId: string): string | null {
  const select = useCallback(
    (state: WindowPaneState) => state.panes[paneId]?.activeEditorTabId ?? null,
    [paneId],
  )
  return useStore(windowPaneStore, select)
}
