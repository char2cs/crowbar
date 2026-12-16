import type { DocumentRef } from '@/lib/api/documents'
import type { EditorTabBase } from './editor-tab-base'

export interface MarkdownPreviewContent extends EditorTabBase {
  type: 'markdownPreview'
  content: string
  source: DocumentRef
}
