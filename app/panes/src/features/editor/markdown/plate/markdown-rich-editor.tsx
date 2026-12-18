import type { DocumentRef } from '@/lib/api/document/documents'
import { RichMarkdownEditor } from './rich-markdown-editor'
import { useRichEditorBindings } from './use-rich-editor-bindings'

interface MarkdownRichEditorProps {
  bufferId: string
  doc: DocumentRef | null
  content: string | null
}

export function MarkdownRichEditor({ bufferId, doc, content }: MarkdownRichEditorProps) {
  const bindings = useRichEditorBindings(bufferId, doc)
  return <RichMarkdownEditor {...bindings} content={content} />
}
