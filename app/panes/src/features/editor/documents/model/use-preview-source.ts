import { useMemo } from 'react'
import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
import type { DocumentRef } from '@/lib/api/document/documents'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'
import { documentRefOf, documentUri, refFromUri } from '../registry/document-ref'
import { useDocumentText } from './use-document-text'

interface PreviewSource {
  shown: boolean
  doc: DocumentRef | null
  content: string
}

function previewKind(buffer: PaneContent | undefined) {
  return buffer?.type === 'markdownPreview' || buffer?.type === 'htmlPreview' ? buffer : undefined
}

function sourceDocOf(buffer: PaneContent | undefined) {
  const preview = previewKind(buffer)
  if (preview) return preview.source
  return buffer && isEditorContent(buffer) ? documentRefOf(buffer) : null
}

function selectPreviewSource(state: WindowPaneState, bufferId: string | undefined) {
  const id = bufferId ?? state.panes[state.activePaneId]?.activeEditorTabId
  const buffer = id ? state.buffers.find((b) => b.id === id) : undefined
  const doc = sourceDocOf(buffer)
  return {
    shown: Boolean(buffer),
    uri: doc ? documentUri(doc) : null,
    snapshot: previewKind(buffer)?.content ?? '',
  }
}

export function usePreviewSource(bufferId?: string): PreviewSource {
  const { shown, uri, snapshot } = useStore(
    windowPaneStore,
    useShallow((state) => selectPreviewSource(state, bufferId)),
  )
  const doc = useMemo(() => (uri ? refFromUri(uri) : null), [uri])
  const content = useDocumentText(doc) ?? snapshot
  return { shown, doc, content }
}
