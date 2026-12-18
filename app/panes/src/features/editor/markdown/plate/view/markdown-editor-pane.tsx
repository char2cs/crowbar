import { useCallback, useMemo } from 'react'
import { ErrorBoundary } from '@/components/error-boundary'
import {
  documentRefOf,
  documentUri,
  refFromUri,
} from '@/features/editor/documents/registry/document-ref'
import { useDocumentText } from '@/features/editor/documents/model/use-document-text'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { useBufferById } from '@/features/workspace/stores/hooks/use-buffer-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { FallbackToSource } from './fallback-to-source'
import { MarkdownRichEditor } from '../edit/markdown-rich-editor'
import { useMarkdownViewStore } from './markdown-view-store'
import { MarkdownViewToggle } from './markdown-view-toggle'

interface MarkdownEditorPaneProps {
  paneId: string
  bufferId: string
}

export function MarkdownEditorPane({ bufferId }: MarkdownEditorPaneProps) {
  const buffer = useBufferById(bufferId)
  const uri =
    buffer && isEditorContent(buffer) && buffer.path ? documentUri(documentRefOf(buffer)) : null
  const doc = useMemo(() => (uri ? refFromUri(uri) : null), [uri])
  const content = useDocumentText(doc)

  const fallbackToSource = useCallback(() => {
    useMarkdownViewStore.getState().setView(bufferId, 'source')
    toast.error('Rich markdown editor failed', 'Switched to source view for this file.')
  }, [bufferId])

  return (
    <div className="relative h-full">
      <div className="absolute right-2 top-2 z-[60] rounded-md bg-background/80 backdrop-blur-sm">
        <MarkdownViewToggle bufferId={bufferId} />
      </div>
      <ErrorBoundary key={bufferId} fallback={<FallbackToSource onMount={fallbackToSource} />}>
        <MarkdownRichEditor bufferId={bufferId} doc={doc} content={content} />
      </ErrorBoundary>
    </div>
  )
}
